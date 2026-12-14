package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func commandMap(cfg *config) error {

	if cfg.Next != nil {
		cfg.Previous = cfg.currentUrl
		cfg.currentUrl = cfg.Next
	}

	return doGetReq(cfg)
}

func commandMapb(cfg *config) error {
	if cfg.Previous == nil {
		fmt.Println("You're on the first page")
		return nil
	}

	cfg.Next = cfg.currentUrl
	cfg.currentUrl = cfg.Previous

	return doGetReq(cfg)
}

func doGetReq(cfg *config) error {

	res, err := http.Get(*cfg.currentUrl)
	if err != nil {
		fmt.Printf("Network Error: %s", err.Error())
		return err
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		fmt.Printf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
		return errors.New("Response failed")
	}
	if err != nil {
		fmt.Printf("Error occurred: %s", err.Error())
		return err
	}

	err = json.Unmarshal(body, cfg)
	if err != nil {
		return err
	}

	// fmt.Printf("printing %d map results\n", len(cfg.Results))
	for _, v := range cfg.Results {
		fmt.Println(v.Name)
	}

	return nil
}
