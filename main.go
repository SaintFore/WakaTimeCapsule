package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type Languages struct {
	Name         string  `json:"name"`
	TotalSeconds float64 `json:"total_seconds"`
	Text         string  `json:"text"`
	Percent      float64 `json:"percent"`
}
type GrandTotal struct {
	TotalSeconds float64 `json:"total_seconds"`
	Text         string  `json:"text"`
}
type Categories struct {
	Name         string  `json:"name"`
	TotalSeconds float64 `json:"total_seconds"`
	Text         string  `json:"text"`
	Percent      float64 `json:"percent"`
}
type Projects struct {
	Name         string  `json:"name"`
	TotalSeconds float64 `json:"total_seconds"`
	Text         string  `json:"text"`
	Percent      float64 `json:"percent"`
}
type Range struct {
	Date string `json:"date"`
}
type Response struct {
	Data []struct {
		Languages  []Languages  `json:"languages"`
		GrandTotal GrandTotal   `json:"grand_total"`
		Categories []Categories `json:"categories"`
		Projects   []Projects   `json:"projects"`
		Range      Range        `json:"range"`
	} `json:"data"`
}

func main() {
	_ = godotenv.Load(".env")
	apiKey := os.Getenv("WAKA_TIME_API")
	// fmt.Prfloat64ln("api:", apiKey)
	if apiKey == "" {
		log.Fatal("Error loading .env file")
	}

	baseURL := "https://wakatime.com/api/v1/users/current/summaries" + "?api_key=" + apiKey + "&start=yesterday&end=yesterday"
	resp, err := http.Get(baseURL)
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Status)
	if resp.StatusCode != http.StatusOK {
		panic("failed to get data from WakaTime API\nStatus:" + resp.Status)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	// fmt.Println(string(body))

	var respData Response
	err = json.Unmarshal(body, &respData)
	if err != nil {
		panic(err)
	}

	for _, data := range respData.Data {
		fmt.Printf("Date: %s\n", data.Range.Date)
		fmt.Printf("Total Coding Time: %s\n", data.GrandTotal.Text)
	}

	date := respData.Data[0].Range.Date
	filename := fmt.Sprintf("data/%s.json", date)
	err = os.MkdirAll("data", os.ModePerm)
	if err != nil {
		panic(err)
	}
	output, err := json.MarshalIndent(respData, "", "  ")
	if err != nil {
		panic(err)
	}
	err = os.WriteFile(filename, output, 0o644)
	if err != nil {
		panic(err)
	}
}
