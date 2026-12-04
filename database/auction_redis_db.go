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
	bid_price   uint64
	record_time time.Time
}

type AuctionInfo struct {
	Auction_id       uint64
	starting_price   uint64
	minimum_increase uint64
	started_at       time.Time
	ended_at         time.Time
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

func (db *AuctionEventManager) PublishAuction(ctx context.Context, auction_info AuctionInfo) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key_prefix string = fmt.Sprintf(db.key_pattern, auction_info.Auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	pipe := executor.Pipeline()
	pipe.Set(timeout_ctx, auction_key_prefix+"starting_price", auction_info.starting_price, 0)
	pipe.Set(timeout_ctx, auction_key_prefix+"minimum_increase", auction_info.minimum_increase, 0)
	pipe.Set(timeout_ctx, auction_key_prefix+"started_at", auction_info.started_at.Format(time.RFC3339), 0)
	pipe.Set(timeout_ctx, auction_key_prefix+"ended_at", auction_info.ended_at.Format(time.RFC3339), 0)
	pipe.LPush(timeout_ctx, auction_key_prefix+"access_list", "")
	pipe.LPop(timeout_ctx, auction_key_prefix+"access_list")

	if _, err := pipe.Exec(timeout_ctx); err != nil {
		return fmt.Errorf("execute pipeline fail: %w", err)
	}

	return nil
}

func (db *AuctionEventManager) CheckPermissionForBid(ctx context.Context, auction_id uint64, open_id string) (bool, error) {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return false, fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key_prefix string = fmt.Sprintf(db.key_pattern, auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	values, err := executor.LRange(timeout_ctx, auction_key_prefix+"access_list", 0, -1).Result()
	if err != nil {
		return false, fmt.Errorf("get access list fail: %w", err)
	}

	for _, item := range values {
		if item == open_id {
			return true, nil
		}
	}

	return false, nil
}

func (db *AuctionEventManager) AuthorizeToBid(ctx context.Context, auction_id uint64, open_id string) error {

	executor, err := db.dms.GetRedisExecutor()
	if err != nil {
		return fmt.Errorf("get executor fail: %w", err)
	}

	var auction_key_prefix string = fmt.Sprintf(db.key_pattern, auction_id)

	timeout_ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	length, err := executor.LPushX(timeout_ctx, auction_key_prefix+"access_list", open_id).Result()
	if err != nil {
		return fmt.Errorf("exec fail: %w", err)
	}

	if length == 0 {
		return errors.New("unknown auction\n")
	}

	return nil
}

func (db *AuctionEventManager) Bid(auction_id uint64, event AuctionEvent) error {

}
