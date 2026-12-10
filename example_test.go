package wyd_test

import (
	"context"
	"log"

	wyd "github.com/lascyb/WYD-sdk-golang"
)

func ExampleNewClient() {
	client, err := wyd.NewClient("yourAppId", "yourAppSecretBase64",
		wyd.WithBaseURL(wyd.BaseURLTest),
		wyd.WithSource("YOURSRC"),
	)
	if err != nil {
		log.Fatal(err)
	}

	var resp map[string]any
	if err := client.Do(context.Background(), "/oms/openapi/common/v1/getAllWarehouseByCustomer", map[string]any{}, &resp); err != nil {
		log.Fatal(err)
	}
	log.Println(resp)
}
