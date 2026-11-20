package main

import (
	"fmt"
	"my_golang_demo/database"
)

func main() {

	// http.HandleFunc("/login", login.HandleLoginReq)

	// err := http.ListenAndServe(":9090", nil)
	// if err != nil {
	// 	fmt.Println("listen fail")
	// }

	db := database.Figures_trade_db{}
	if err := db.Init(); err != nil {
		fmt.Println(err)
	}
	if err := db.CreateAppUserInfoTable(); err != nil {
		fmt.Println(err)
	}
}
