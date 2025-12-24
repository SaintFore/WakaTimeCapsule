package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

func initDB(filepath string) *sql.DB {
	db, err := sql.Open("sqlite3", filepath)
	if err != nil {
		panic(err)
	}
	err = db.Ping()
	if err != nil {
		panic(err)
	}
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS days (
	date TEXT PRIMARY KEY,
	total_seconds REAL,
	text TEXT
	);
	CREATE TABLE IF NOT EXISTS languages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date TEXT,
	name TEXT,
	total_seconds REAL,
	text TEXT,
	percent REAL,
	FOREIGN KEY(date) REFERENCES days(date)
	);
	`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		panic(err)
	}
	return db
}

func saveDataWithTx(db *sql.DB, date string, summary GrandTotal, languages []Languages) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	upsertSQL := `
	INSERT INTO days (date, text, total_seconds) 
	VALUES (?, ?, ?) 
	ON CONFLICT(date) DO UPDATE SET 
	text = excluded.text, 
	total_seconds = excluded.total_seconds;
	`
	deleteLanguages := `
	DELETE FROM languages WHERE date = ?
	`
	insertLangeuages := `
	INSERT INTO languages (date, name, total_seconds, text, percent) 
	VALUES (?, ?, ?, ?, ?)
	`
	_, err = tx.Exec(upsertSQL, date, summary.Text, summary.TotalSeconds)
	if err != nil {
		return err
	}
	_, err = tx.Exec(deleteLanguages, date)
	if err != nil {
		return err
	}
	for _, lang := range languages {
		_, err = tx.Exec(insertLangeuages, date, lang.Name, lang.TotalSeconds, lang.Text, lang.Percent)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func getDayData(db *sql.DB, date string) (string, float64, error) {
	var text string
	var totalSeconds float64
	getDaySQL := `
	SELECT text, total_seconds FROM days WHERE date = ?
	`
	row := db.QueryRow(getDaySQL, date)
	err := row.Scan(&text, &totalSeconds)
	if err != nil {
		return "", 0, err
	}
	return text, totalSeconds, nil
}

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

	db := initDB("wakatime.db")
	defer func() { _ = db.Close() }()
	err = saveDataWithTx(db, date, respData.Data[0].GrandTotal, respData.Data[0].Languages)
	if err != nil {
		panic(err)
	}
	text, totalSeconds, err := getDayData(db, date)
	if err != nil {
		panic(err)
	}
	fmt.Printf("总共时间为: %v, 秒数为: %v", text, totalSeconds)
}
