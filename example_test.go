package jdl_test

import (
	"context"
	"log"

	jdl "github.com/lascyb/JDL-sdk-golang"
)

func ExampleNewClient() {
	client, err := jdl.NewClient("yourAppKey", "yourAppSecret",
		jdl.WithBaseURL(jdl.BaseURLUAT),
		jdl.WithDomain("JD_FOP_Overseas_Warehouse"),
		jdl.WithAccessToken("yourAccessToken"),
	)
	if err != nil {
		log.Fatal(err)
	}

	req := []map[string]any{{
		"customerBillCode": "order-001",
		"warehouseCode":    "WMS0001",
	}}
	var resp map[string]any
	if err := client.Do(context.Background(), "/fop/service/deliveryInstock", req, &resp); err != nil {
		log.Fatal(err)
	}
	log.Println(resp)
}
