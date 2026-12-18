package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// tag 与 redis_key_prefix 相拼接生成 AuctionInfo 在 redis 中存储的 key
const (
	CURRENT_PRICE_TAG    = "current_price"
	HIGHEST_BIDDER_TAG   = "highest_bidder"
	STARTING_PRICE_TAG   = "starting_price"
	MINIMUN_INCREASE_TAG = "minimum_increase"
	STATUS_TAG           = "status"
	STARTED_AT_TAG       = "started_at"
	ENDED_AT_TAG         = "ended_at"
	ACCESS_LIST_TAG      = "access_list"
	BID_RECORD_LIST_TAG  = "bid_record_list"
)

// 拍卖过程各个阶段
const (
	PREVIEW_STATUS          = "preview"          // 公示中
	SCHEDULED_STATUS        = "scheduled"        // 待开拍
	BIDDING_STATUS          = "bidding"          // 拍卖中
	EXTENDED_BIDDING_STATUS = "extended_bidding" // 延时竞价
	END_STATUS              = "ended"            // 已结束
)

// 各个 redis 二级标签的文本值，用于 Lua 脚本中使用的公共常量
const AUCTION_LUA_CONSTANTS = `
    local CURRENT_PRICE = "` + CURRENT_PRICE_TAG + `"
	local HIGHEST_BIDDER = "` + HIGHEST_BIDDER_TAG + `"
    local STARTING_PRICE = "` + STARTING_PRICE_TAG + `"
    local MINIMUM_INCREASE = "` + MINIMUN_INCREASE_TAG + `"
    local STATUS = "` + STATUS_TAG + `"
    local STARTED_AT = "` + STARTED_AT_TAG + `"
    local ENDED_AT = "` + ENDED_AT_TAG + `"

    local PREVIEW = "` + PREVIEW_STATUS + `"
    local SCHEDULED = "` + SCHEDULED_STATUS + `"
    local BIDDING = "` + BIDDING_STATUS + `"
    local EXTENDED_BIDDING = "` + EXTENDED_BIDDING_STATUS + `"
    local ENDED = "` + END_STATUS + `"
`

const AUCTION_BID_LUA_SCRIPT_STRING = AUCTION_LUA_CONSTANTS +
	`
	if redis.call("EXISTS", KEYS[1]) == 0 then
		return 0
	end

	local auction_info = redis.call("HMGET", KEYS[1],
		CURRENT_PRICE, STARTING_PRICE, MINIMUM_INCREASE, ENDED_AT, HIGHEST_BIDDER)

	local current_price = tonumber(info[1])
	local starting_price = tonumber(info[2])
	local minimum_increase = tonumber(info[3])
	local auction_end_time = tonumber(info[4])
	local highest_bidder = info[5]

	local time_for_extend_bid = tonumber(ARGV[3])
	local user_bid_price = tonumber(ARGV[1])

	local current_time = redis.call("TIME")
	local now = tonumber(current_time[1]) * 1000 + math.floor(tonumber(current_time[2]) / 1000)
	local new_end_time = now + time_for_extend_bid

	if now > auction_end_time then
		return -1
	end

	if current_price == 0 then
		if user_bid_price < starting_price then
			return 0
		end
	elseif user_bid_price < (current_price + minimum_increase) then
		return 0
	end

	redis.call("HSET", KEYS[1], CURRENT_PRICE, ARGV[1])
	redis.call("RPUSH", KEYS[2], ARGV[2])

	if highest_bidder == ARGV[4] then
		return 1
	end
	
	redis.call("HSET", KEYS[1], HIGHEST_BIDDER, ARGV[4])

	if new_end_time > auction_end_time then
		redis.call("HSET", KEYS[1], AUCTION_END_TIME, new_end_time)
		redis.call("HSET", KEYS[1], STATUS, EXTENDED_BIDDING)
	end

	return 1
	`

var BID_SCRIPT = redis.NewScript(AUCTION_BID_LUA_SCRIPT_STRING)

type AuctionEvent struct {
	User_id     string
	Bid_price   uint64
	Record_time time.Time
}

func (event AuctionEvent) MarshalBinary() ([]byte, error) {
	return json.Marshal(event)
}

func (event *AuctionEvent) UnmarshalBinary(byte_data []byte) error {
	return json.Unmarshal(byte_data, event)
}

type AuctionInfo struct {
	Starting_price   uint64
	Minimum_increase uint64
	bid_deposit      uint64
	Started_at       time.Time
	Ended_at         time.Time
}

type AuctionTimer interface {
	OnTimeout() error
}

type StateChangeTimer struct {
	auction_id          string
	Time_for_preview    time.Duration
	Time_for_extend_bid time.Duration
	Started_at          time.Time
	Ended_at            time.Time
	timer               *time.Timer
}

func (t *StateChangeTimer) OnTimeout(manager *AuctionEventManager) error {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	auction_state, err := manager.GetAuctionState(ctx, t.auction_id)
	if err != nil {
		return fmt.Errorf("get auction state fail: %w", err)
	}

	var change_result error
	switch auction_state {
	case PREVIEW_STATUS:
		change_result = manager.ChangeAuctionState(ctx, t.auction_id, SCHEDULED_STATUS)
		if change_result != nil {
			break
		}
		t.timer.Reset(time.Until(t.Started_at))
	case SCHEDULED_STATUS:
		change_result = manager.ChangeAuctionState(ctx, t.auction_id, BIDDING_STATUS)
		if change_result != nil {
			break
		}
		t.timer.Reset(time.Until(t.Ended_at))
	case EXTENDED_BIDDING_STATUS:
		change_result = manager.ChangeAuctionState(ctx, t.auction_id, END_STATUS)
		if change_result != nil {
			break
		}
		t.timer.Reset(time.Until(t.Ended_at))
	case BIDDING_STATUS:
		change_result = manager.ChangeAuctionState(ctx, t.auction_id, END_STATUS)
	}

	if change_result != nil {
		return fmt.Errorf("change auction state fail: %w", change_result)
	}

	return nil
}

type AuctionTimerGroup struct {
	State_change_timer *StateChangeTimer
}

type AuctionEventManager struct {
	dms           redisDatabase
	key_pattern   string
	timer_mutex   sync.Mutex
	timer_manager map[string]*AuctionTimerGroup // key: auction_id
}

func (db *AuctionEventManager) Init(dms_config config.DmsConfig) error {

	db.key_pattern = "auction:auction_info:%s:"
	db.timer_manager = make(map[string]*AuctionTimerGroup)
	conf, ok := dms_config.(*config.RedisConfig)
	if !ok {
		return fmt.Errorf("UserTokenCache recv invalid config type")
	}

	if err := db.dms.Init(conf); err != nil {
		return fmt.Errorf("%s init fail: %w\n", conf.Db_name, err)
	}

	return nil
}

func (db *AuctionEventManager) GetAuctionState(ctx context.Context, auction_id string) (string, error) {
	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return "", fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)

	script_pattern := `
	if redis.call("EXISTS", KEYS[1]) == 0 then
		return ""
	end

	return redis.call("HGET", KEYS[1], "%s")
	`

	script := fmt.Sprintf(script_pattern, STATUS_TAG)
	result, err := executor.Eval(ctx, script, []string{auction_key}, nil).Text()
	if err != nil {
		return "", fmt.Errorf("redis eval fail: %w", err)
	}

	if result == "" {
		return "", errors.New("unknown auction\n")
	}

	return result, nil
}

func (db *AuctionEventManager) ChangeAuctionState(ctx context.Context, auction_id string, state string) error {
	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)

	script_pattern := `
	if redis.call("EXISTS", KEYS[1]) == 0 then
		return ""
	end

	redis.call("HSET", KEYS[1], "%s", ARGV[1])
	`

	script := fmt.Sprintf(script_pattern, STATUS_TAG)
	if err := executor.Eval(ctx, script, []string{auction_key}, []string{state}).Err(); err != nil {
		return fmt.Errorf("redis eval fail: %w", err)
	}

	return nil
}

func (db *AuctionEventManager) PublishAuction(ctx context.Context, auction_info AuctionInfo) error {

	auction_id := uuid.NewString()

	if err := db.validateAuctionInfo(ctx, auction_info); err != nil {
		return fmt.Errorf("auction info invalid: %w", err)
	}

	if err := db.saveAuctionInfo(ctx, auction_id, auction_info); err != nil {
		return fmt.Errorf("save info fail: %w", err)
	}

	db.createAuctionTimers(auction_id, auction_info)

	return nil
}

func (db *AuctionEventManager) createAuctionTimers(auction_id string, auction_info AuctionInfo) {

	db.timer_mutex.Lock()
	defer db.timer_mutex.Unlock()

	var timer_group *AuctionTimerGroup = &AuctionTimerGroup{
		State_change_timer: &StateChangeTimer{
			auction_id:          auction_id,
			Time_for_preview:    12 * time.Hour,
			Time_for_extend_bid: 5 * time.Minute,
			Started_at:          auction_info.Started_at,
			Ended_at:            auction_info.Ended_at,
		},
	}

	timer_group.State_change_timer.timer = time.AfterFunc(12*time.Hour, func() {
		if err := timer_group.State_change_timer.OnTimeout(db); err != nil {
			timer_group.State_change_timer.timer.Stop()
		}
	})

	db.timer_manager[auction_id] = timer_group
}

func (db *AuctionEventManager) validateAuctionInfo(ctx context.Context, auction_info AuctionInfo) error {

	if auction_info.Ended_at.Equal(auction_info.Started_at) {
		return errors.New("auction end time invalid")
	}

	return nil
}

func (db *AuctionEventManager) saveAuctionInfo(ctx context.Context, auction_id string, auction_info AuctionInfo) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := executor.HSet(timeout_ctx, auction_key,
		CURRENT_PRICE_TAG, 0,
		HIGHEST_BIDDER_TAG, "",
		STARTING_PRICE_TAG, auction_info.Starting_price,
		MINIMUN_INCREASE_TAG, auction_info.Minimum_increase,
		STATUS_TAG, PREVIEW_STATUS,
		STARTED_AT_TAG, auction_info.Started_at.UnixMilli(),
		ENDED_AT_TAG, auction_info.Ended_at.UnixMilli(),
	).Err(); err != nil {
		return fmt.Errorf("save info into redis fail: %w", err)
	}

	return nil
}

func (db *AuctionEventManager) CheckPermissionForBid(ctx context.Context, auction_id string, open_id string) (bool, error) {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return false, fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const script = `
	if redis.call("EXISTS", KEYS[1]) == 0 then
		return -1
	end

	return redis.call("SISMEMBER", KEYS[2], ARGV[1])
	`

	result, err := executor.Eval(
		timeout_ctx,
		script,
		[]string{auction_key, auction_key + ACCESS_LIST_TAG},
		open_id,
	).Int()

	if err != nil {
		return false, fmt.Errorf("redis eval fail: %w", err)
	}

	switch result {
	case -1:
		return false, errors.New("unknown auction\n")
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("unexpected redis result: %d", result)
	}
}

func (db *AuctionEventManager) AuthorizeToBid(ctx context.Context, auction_id string, open_id string) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const script = `
	if redis.call("EXISTS", KEYS[1]) == 0 then
		return -1
	end

	return redis.call("SADD", KEYS[2], ARGV[1])
	`

	result, err := executor.Eval(
		timeout_ctx, script,
		[]string{auction_key, auction_key + ACCESS_LIST_TAG},
		open_id).Int()

	if err != nil {
		return fmt.Errorf("redis eval fail: %w", err)
	}

	switch result {
	case -1:
		return errors.New("unknown auction\n")
	case 0:
		return errors.New("Authorization has already been granted\n")
	case 1:
		return nil
	default:
		return fmt.Errorf("unexpected redis result: %d", result)
	}
}

// 目前缺少错误回退以及延时竞价
func (db *AuctionEventManager) Bid(ctx context.Context, auction_id string, event AuctionEvent) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)
	var bid_record_list_key string = auction_key + BID_RECORD_LIST_TAG

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	time_for_extend_bid := db.timer_manager[auction_id].State_change_timer.Time_for_extend_bid
	result, err := BID_SCRIPT.Run(
		timeout_ctx,
		executor,
		[]string{auction_key, bid_record_list_key},
		event.Bid_price,
		event,
		time_for_extend_bid.Milliseconds(),
		event.User_id,
	).Int()

	if err != nil {
		return fmt.Errorf("redis eval fail: %w", err)
	}

	switch result {
	case -1:
		return errors.New("auction is finished\n")
	case 0:
		return errors.New("bid price is invalid\n")
	case 1:
		return nil
	default:
		return fmt.Errorf("unexpected redis result: %d", result)
	}
}
