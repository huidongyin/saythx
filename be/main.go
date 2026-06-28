package main

import (
	"encoding/json"
	"fmt"
	"github.com/gomodule/redigo/redis"
	"github.com/satori/go.uuid"
	"log"
	"net"
	"net/http"
	"os"
)

type ThxData struct {
	From    string `json:"from"`
	Content string `json:"content"`
	To      string `json:"to"`
}

type HonorData struct {
	Name  string `json:"name"`
	Score string `json:"score"`
}

type HonorDataslice struct {
	HonorDatas []HonorData
}

func SayThx(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var data ThxData
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		key := uuid.NewV4()

		c, err := redis.Dial("tcp", os.Getenv("REDIS_HOST")+":6379")
		if err != nil {
			http.Error(w, "Redis unavailable", http.StatusInternalServerError)
			log.Println("Redis Dial error:", err)
			return
		}
		defer c.Close()

		if _, err := c.Do("HMSET", redis.Args{}.Add(key).AddFlat(&data)...); err != nil {
			http.Error(w, "Failed to save data", http.StatusInternalServerError)
			log.Println("HMSET error:", err)
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	} else {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}

func GetHonorList(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		c, err := redis.Dial("tcp", os.Getenv("REDIS_HOST")+":6379")
		if err != nil {
			http.Error(w, "Redis unavailable", http.StatusInternalServerError)
			log.Println("Redis Dial error:", err)
			return
		}
		defer c.Close()

		data, err := redis.Strings(c.Do("ZREVRANGEByScore", "honorlist", "+inf", "-inf", "WITHSCORES", "limit", 0, 20))
		if err != nil {
			http.Error(w, "Failed to query data", http.StatusInternalServerError)
			log.Println("ZREVRANGEByScore error:", err)
			return
		}

		var d HonorDataslice
		for i := 0; i < len(data); i += 2 {
			d.HonorDatas = append(d.HonorDatas, HonorData{Name: data[i], Score: data[i+1]})
		}

		j, err := json.Marshal(d)
		if err != nil {
			http.Error(w, "Internal error", http.StatusInternalServerError)
			log.Println("JSON marshal error:", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, string(j))
	} else {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}

func main() {
    log.Println("=== VERSION WITH TCP4 LISTENER ===")
	http.HandleFunc("/api/v1/list", GetHonorList)
	http.HandleFunc("/api/v1/saythx", SayThx)

	// 强制使用 IPv4 监听（解决 NodePort 访问问题）
	ln, err := net.Listen("tcp4", ":8080")
	if err != nil {
		log.Fatal("Failed to create listener:", err)
	}

	log.Println("server starting... (listening on IPv4 0.0.0.0:8080)")
	log.Fatal(http.Serve(ln, nil))
}