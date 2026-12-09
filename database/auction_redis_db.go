package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"slices"
	"time"

	"github.com/google/uuid"
)

type AuctionEvent struct {
	User_id     string
	bid_price   uint64
	record_time time.Time
}

type AuctionInfo struct {
	Starting_price   uint64
	Minimum_increase uint64
	Status           string
	Started_at       time.Time
	Ended_at         time.Time
	Access_list      []string
	Bid_record_list  []AuctionEvent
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
	data, err := json.Marshal(auction_info)
	if err != nil {
		return fmt.Errorf("json marshal fail: %w", err)
	}

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	validity_period := auction_info.Ended_at.Sub(auction_info.Started_at)
	if err := executor.Set(timeout_ctx, auction_key, data, validity_period).Err(); err != nil {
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

	values, err := executor.Get(timeout_ctx, auction_key).Bytes()
	if err != nil {
		return false, fmt.Errorf("get info fail: %w", err)
	}

	var auction_info AuctionInfo
	if err := json.Unmarshal(values, &auction_info); err != nil {
		return false, fmt.Errorf("decode json byte fail: %w", err)
	}

	if slices.Contains(auction_info.Access_list, open_id) {
		return true, nil
	}

	return false, nil
}

func (db *AuctionEventManager) AuthorizeToBid(ctx context.Context, auction_id uint64, open_id string) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key string = fmt.Sprintf(db.key_pattern, auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return nil
}

func (db *AuctionEventManager) Bid(ctx context.Context, auction_id uint64, event AuctionEvent) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key_prefix string = fmt.Sprintf(db.key_pattern, auction_id)

	mutex_value := uuid.NewString()
	mutex_key := auction_key_prefix + "bid_record_mutex"

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	// 对对应商品的竞拍信息上互斥锁
	if _, err := executor.SetEx(timeout_ctx, mutex_key, mutex_value, 3*time.Second).Result(); err != nil {
		return fmt.Errorf("get mutex fail: %w", err)
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("json marshal fail: %w", err)
	}

	length, err := executor.LPushX(timeout_ctx, auction_key_prefix+"bid_record_list", data).Result()
	if err != nil {
		return fmt.Errorf("exec fail: %w", err)
	}

	if length == 0 {
		return errors.New("unknown auction\n")
	}

	return nil
}
