package database

import (
	"context"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"time"
)

type AuctionEvent struct {
	User_id     string
	Bid_price   uint64
	Record_time time.Time
}

const (
	CURRENT_PRICE_TAG    = "current_price"
	STARTING_PRICE_TAG   = "starting_price"
	MINIMUN_INCREASE_TAG = "minimum_increase"
	STATUS_TAG           = "status"
	STARTED_AT_TAG       = "started_at"
	ENDED_AT_TAG         = "ended_at"
	ACCESS_LIST_TAG      = "access_list"
	BID_RECORD_LIST_TAG  = "bid_record_list"
)

type AuctionInfo struct {
	Current_price    uint64
	Starting_price   uint64
	Minimum_increase uint64
	Status           string
	Started_at       time.Time
	Ended_at         time.Time
}

type AuctionEventManager struct {
	dms         redisDatabase
	key_pattern string
}

func (db *AuctionEventManager) Init(dms_config config.DmsConfig) error {

	db.key_pattern = "auction:auction_info:%d:"
	conf, ok := dms_config.(*config.RedisConfig)
	if !ok {
		return fmt.Errorf("UserTokenCache recv invalid config type")
	}

	if err := db.dms.Init(conf); err != nil {
		return fmt.Errorf("%s init fail: %w\n", conf.Db_name, err)
	}

	return nil
}

func (db *AuctionEventManager) PublishAuction(ctx context.Context, auction_id uint64, auction_info AuctionInfo) error {

	if err := db.validateAuctionInfo(ctx, auction_id, auction_info); err != nil {
		return fmt.Errorf("auction info invalid: %w", err)
	}

	if err := db.saveAuctionInfo(ctx, auction_id, auction_info); err != nil {
		return fmt.Errorf("save info fail: %w", err)
	}

	return nil
}

func (db *AuctionEventManager) validateAuctionInfo(ctx context.Context, auction_id uint64, auction_info AuctionInfo) error {

	if auction_info.Ended_at.Equal(auction_info.Started_at) {
		return errors.New("auction end time invalid")
	}

	return nil
}

func (db *AuctionEventManager) saveAuctionInfo(ctx context.Context, auction_id uint64, auction_info AuctionInfo) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := executor.HSet(timeout_ctx, auction_key,
		CURRENT_PRICE_TAG, auction_info.Current_price,
		STARTING_PRICE_TAG, auction_info.Starting_price,
		MINIMUN_INCREASE_TAG, auction_info.Minimum_increase,
		STARTED_AT_TAG, auction_info.Started_at.Format(time.RFC3339),
		ENDED_AT_TAG, auction_info.Ended_at.Format(time.RFC3339),
	).Err(); err != nil {
		return fmt.Errorf("save info into redis fail: %w", err)
	}

	return nil
}

func (db *AuctionEventManager) CheckPermissionForBid(ctx context.Context, auction_id uint64, open_id string) (bool, error) {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return false, fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const script = `
	if redis.call("EXISTS", KEY[1]) == 0 then
		return -1
	end

	return redis.call("SISMEMBER", KEY[2], ARGV[1])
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

func (db *AuctionEventManager) AuthorizeToBid(ctx context.Context, auction_id uint64, open_id string) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const script = `
	if redis.call("EXISTS", KEY[1]) == 0 then
		return -1
	end

	return redis.call("SADD", KEY[2], ARGV[1])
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
func (db *AuctionEventManager) Bid(ctx context.Context, auction_id uint64, event AuctionEvent) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)
	var bid_record_list_key string = auction_key + BID_RECORD_LIST_TAG

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const script_pattern = `
	if redis.call("EXISTS", KEY[1]) == 0 then
		return 0
	end

	local current_price = tonumber(redis.call("HGET", KEY[1], %s))
	local starting_price = tonumber(redis.call("HGET", KEY[1], %s))
	local minimum_increase = tonumber(redis.call("HGET", KEY[1], %s))
	local user_bid_price = tonumber(ARGV[1])

	if current_price == 0 then
		if user_bid_price < starting_price then
			return 0
		end
	end

	if user_bid_price < (current_price + minimum_price) then
		return 0
	end

	redis.call("HSET", KEY[1], %s, ARGV[1])
	redis.call("RPUSH", KEY[2], ARGV[2])
	
	return 1
	`

	script := fmt.Sprintf(
		script_pattern,
		CURRENT_PRICE_TAG,
		STARTING_PRICE_TAG,
		MINIMUN_INCREASE_TAG,
		CURRENT_PRICE_TAG,
	)

	result, err := executor.Eval(
		timeout_ctx,
		script,
		[]string{auction_key, bid_record_list_key},
		event.Bid_price,
		event,
	).Int()

	if err != nil {
		return fmt.Errorf("redis eval fail: %w", err)
	}

	if result == 0 {
		return errors.New("bid price is invalid\n")
	}

	return nil
}
