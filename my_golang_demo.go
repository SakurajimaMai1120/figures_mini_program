package main

import (
	"fmt"
	// "net/http"
	// "my_golang_demo/login"
	"my_golang_demo/database"
)

func main() {

	if create_err := database.CreateAppUserInfoTable(); create_err != nil {
		fmt.Println(create_err)
	}

	// http.HandleFunc("/login", login.HandleLoginReq)

	// err := http.ListenAndServe(":9090", nil)
	// if err != nil {
	// 	fmt.Println("listen fail")
	// }
}
