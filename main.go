package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

type Task struct {
	Id     int    `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

func ReadTask() []Task {
	file, err := ioutil.ReadFile("task.json")
	if err != nil {
		panic(err)
	}

	var data []Task
	err = json.Unmarshal(file, &data)
	if err != nil {
		panic(err)
	}

	return data
}

func ReadTaskDone() []Task {
	var data []Task

	file, err := ioutil.ReadFile("task.json")
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(file, &data)
	if err != nil {
		panic(err)
	}

	for _, v := range data {
		if v.Status == "Done" {
			return []Task{v}
		}
	}

	return data
}

func ReadTaskProgress() []Task {
	var data []Task

	file, err := ioutil.ReadFile("task.json")
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(file, &data)
	if err != nil {
		panic(err)
	}

	for _, v := range data {
		if v.Status == "Progress" {
			return []Task{v}
		}
	}

	return data
}

func UpdateTask(id int, task Task) string {
	data := ReadTask()
	data[id-1] = task
	file, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		panic(err)
	}
	err = ioutil.WriteFile("task.json", file, 0644)
	if err != nil {
		panic(err)
	}

	return "Task updated successfully"
}

func DeleteTask(id int) string {
	data := ReadTask()

	index := -1
	for i, v := range data {
		if v.Id == id {
			index = i
			data = append(data[:index], data[index+1:]...)
		}
	}

	if index == -1 {
		return fmt.Errorf("error: Task with id %d not found", id).Error()
	}

	file, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		panic(err)
	}

	err = ioutil.WriteFile("task.json", file, 0644)
	if err != nil {
		panic(err)
	}

	return "Task deleted successfully"
}

func AddTask(task Task) string {
	data := ReadTask()

	for _, v := range data {
		if task.Id == v.Id {
			return fmt.Errorf("error: Task with id %d already exists", task.Id).Error()
		}
	}

	data = append(data, task)
	file, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		panic(err)
	}

	err = ioutil.WriteFile("task.json", file, 0644)
	if err != nil {
		panic(err)
	}

	return "Task added successfully"
}

func main() {
	// .env is optional; values already present in the process environment win.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatalf("load .env: %v", err)
	}

	db, err := connectDB()
	if err != nil {
		log.Fatalf("connect to MySQL: %v", err)
	}
	defer db.Close()
	log.Printf("Connected to MySQL database %q", os.Getenv("DB_NAME"))

	port := strings.TrimPrefix(os.Getenv("DEFAULT_PORT"), ":")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           withLogging(newTaskHandler("task.json")),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Task API listening on http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func connectDB() (*sql.DB, error) {
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		return nil, fmt.Errorf("DB_NAME is required")
	}

	port := envOr("DB_PORT", "3306")
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return nil, fmt.Errorf("DB_PORT must be a valid port number")
	}
	config := mysql.Config{
		User:   envOr("DB_USER", "root"),
		Passwd: os.Getenv("DB_PASSWORD"),
		Net:    "tcp",
		Addr:   net.JoinHostPort(envOr("DB_HOST", "127.0.0.1"), strconv.Itoa(portNumber)),
		DBName: dbName,
	}

	db, err := sql.Open("mysql", config.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
