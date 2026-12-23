package home

import (
	"net/http"
	"time"
)

type seller_info struct {
	Nickname   string
	Avatar_url string
}

type AuctionInfoItem struct {
	Auction_id           string
	Status               string
	Title                string
	Cover_image_url      string
	Tags                 []string
	Seller               seller_info
	Starting_price_cents uint64
	Current_price_cents  uint64
	Final_price_cents    uint64
	Started_at           time.Time
	Ended_at             time.Time
}

type responseMsg struct {
	Server_time time.Time
	items       []AuctionInfoItem
}

func AuctionHomePageHandler(resp_writer http.ResponseWriter, req *http.Request) {

}

func parseHttpRequestBody(req *http.Request) error {

	target_status := req.FormValue("status")

}
