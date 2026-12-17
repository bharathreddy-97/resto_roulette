package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"

	types "github.com/bharathreddy-97/resto_roulette/Types"
	database "github.com/bharathreddy-97/resto_roulette/databases"
)

const (
	HOST_ADDR = "0.0.0.0:8080"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/restaurants", restaurants)
	mux.HandleFunc("/vote", voteRestaurant)
	mux.HandleFunc("/results", getResults)

	http.ListenAndServe(HOST_ADDR, mux)
}

func restaurants(rw http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addRestaurants(rw, r)
	case http.MethodGet:
		getRestaurants(rw, r)
	default:
		rw.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func getRestaurants(rw http.ResponseWriter, r *http.Request) {
	restaurants, err := database.FetchRestaurants(context.Background())
	if err != nil {
		rw.Write([]byte("Failed to fetch restaurants"))
		return
	}

	type Response struct {
		Restuarants []*types.Restaurants `json:"restaurants"`
		SystemInfo  string               `json:"system_info"`
	}

	var response = Response{}
	response.Restuarants = restaurants
	host, _ := os.Hostname()
	os := runtime.GOOS
	response.SystemInfo = fmt.Sprintf("Host name: %s, OS name: %s", host, os)

	rw.Header().Set("Content-Type", "application/json")
	bytesData, _ := json.Marshal(&response)
	rw.Write(bytesData)
}

func addRestaurants(rw http.ResponseWriter, r *http.Request) {
	restaurantBytes, err := io.ReadAll(r.Body)
	if err != nil {
		rw.Write([]byte("error reading restaurants from request"))
		rw.WriteHeader(http.StatusBadRequest)
		return
	}

	type RequestType struct {
		Restaurants []*types.Restaurants `json:"restaurants"`
	}

	var requestType = RequestType{}
	err = json.Unmarshal(restaurantBytes, &requestType)
	if err != nil {
		rw.Write([]byte("error paring restaurants from request"))
		rw.WriteHeader(http.StatusBadRequest)
		return
	}

	err = database.AddRestaurants(r.Context(), requestType.Restaurants)
	if err != nil {
		rw.Write([]byte("error adding restaurants to database"))
		rw.WriteHeader(http.StatusNonAuthoritativeInfo)
		return
	}

	rw.Write([]byte("Rows added successfully"))
	rw.WriteHeader(http.StatusOK)
}

func voteRestaurant(rw http.ResponseWriter, r *http.Request) {

}

func getResults(rw http.ResponseWriter, r *http.Request) {

}
