package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
)

const URL = "https://api.openweathermap.org/data/2.5/weather?appid=5c277c45060b077cb9af91511212dd69&units=metric&q="

type Process struct {
	Cities      []string
	WeatherData []map[string]float64
}

type WeatherResponse struct {
	Name     string
	Weathers []Weather   `json:"weather"`
	Main     WeatherMain `json:"main"`
}

type Weather struct {
	ID          int    `json:"id"`
	Main        string `json:"main"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

type WeatherMain struct {
	Temp      float64 `json:"temp"`
	FeelsLike float64 `json:"feels_like"`
	TempMin   float64 `json:"temp_min"`
	TempMax   float64 `json:"temp_max"`
}

type WorkerPool struct {
	workerCount     int
	workerWg        sync.WaitGroup
	readerWg        sync.WaitGroup
	processChannel  chan string
	responseChannel chan map[string]float64
}

func (wp *WorkerPool) worker(URL string) {
	defer wp.workerWg.Done()
	for city := range wp.processChannel {
		fmt.Println("Processing city:", city)
		resp, err := http.Get((URL + city))
		if err != nil {
			fmt.Println(err)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println(err)
		}
		resp.Body.Close()

		var weatherResponse WeatherResponse

		err = json.Unmarshal(body, &weatherResponse)
		if err != nil {
			fmt.Println(err)
		}

		wp.responseChannel <- map[string]float64{city: weatherResponse.Main.Temp}
		fmt.Println(city, weatherResponse.Main.Temp)

	}
}

func (wp *WorkerPool) Run(weathers *Process) {
	wp.readerWg.Add(1)
	go func() {
		defer wp.readerWg.Done()

		for response := range wp.responseChannel {
			weathers.WeatherData = append(weathers.WeatherData, response)
		}
	}()

	wp.workerWg.Add(wp.workerCount)
	for i := 0; i < wp.workerCount; i++ {
		go wp.worker(URL)
	}

	for _, city := range weathers.Cities {
		wp.processChannel <- city
	}

	close(wp.processChannel)
	wp.workerWg.Wait()
	close(wp.responseChannel)
	wp.readerWg.Wait()

}

func main() {
	weathers := &Process{
		Cities: []string{"Ankara", "Sivas", "Bursa", "İstanbul", "İzmir", "Adana", "Antalya", "Konya", "Gaziantep", "Mersin",
			"Tokyo", "Osaka", "Kyoto", "Hiroshima", "Sapporo", "Nagoya", "Fukuoka", "Yokohama", "Kobe", "Sendai",
			"New York", "Los Angeles", "Chicago", "Houston", "Phoenix", "Philadelphia", "San Antonio", "San Diego", "Dallas", "San Francisco",
			"London", "Manchester", "Birmingham", "Liverpool", "Edinburgh", "Bristol", "Leeds", "Glasgow", "Cardiff", "Belfast",
			"Paris", "Lyon", "Marseille", "Toulouse", "Nice", "Nantes", "Strasbourg", "Bordeaux", "Lille", "Rennes",
			"Berlin", "Munich", "Hamburg", "Frankfurt", "Cologne", "Stuttgart", "Düsseldorf", "Leipzig", "Dresden", "Hannover",
			"Moscow", "Saint Petersburg", "Novosibirsk", "Yekaterinburg", "Kazan", "Nizhny Novgorod", "Samara", "Omsk", "Rostov", "Ufa",
			"Beijing", "Shanghai", "Guangzhou", "Shenzhen", "Chengdu", "Wuhan", "Chongqing", "Xi'an", "Hangzhou", "Nanjing",
			"Cairo", "Lagos", "Nairobi", "Johannesburg", "Casablanca", "Accra", "Addis Ababa", "Dar es Salaam", "Khartoum", "Luanda",
			"Buenos Aires", "São Paulo", "Rio de Janeiro", "Lima", "Bogotá", "Santiago", "Caracas", "Quito", "La Paz", "Montevideo",
		},
	}

	workerPool := WorkerPool{
		workerCount:     10,
		processChannel:  make(chan string),
		responseChannel: make(chan map[string]float64),
	}

	workerPool.Run(weathers)
}
