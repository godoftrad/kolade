package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const apiKey = "8b23a64e7822ea08db47ea1e149e41b9" // OpenWeatherMap API key

// WeatherCondition defines the structure for decoding the JSON response from the API.
type WeatherCondition struct {
	Main        string `json:"main"`
	Description string `json:"description"`
}

type MainInfo struct {
	Temp      float64 `json:"temp"`
	FeelsLike float64 `json:"feels_like"`
	Humidity  int     `json:"humidity"`
}

type WeatherResponse struct {
	Name    string             `json:"name"`
	Weather []WeatherCondition `json:"weather"`
	Main    MainInfo           `json:"main"`
}

// fetchWeather fetches weather data for a city from OpenWeatherMap API,
// formats the result, and sends it into the channel.
func fetchWeather(city string, ch chan<- string, wg *sync.WaitGroup) {
	defer wg.Done() // Mark this goroutine as done when function exits

	// Build API request URL
	url := fmt.Sprintf("http://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", city, apiKey)

	// Send HTTP GET request
	resp, err := http.Get(url)
	if err != nil {
		ch <- fmt.Sprintf("Error fetching weather for %s: %s", city, err)
		return
	}
	defer resp.Body.Close()

	// Read entire response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		ch <- fmt.Sprintf("Error reading response for %s: %s", city, err)
		return
	}

	// Decode JSON into WeatherResponse struct
	var data WeatherResponse
	if err := json.Unmarshal(body, &data); err != nil {
		ch <- fmt.Sprintf("Error decoding weather for %s: %s", city, err)
		return
	}

	// Send formatted weather info to the channel
	ch <- fmt.Sprintf(
		"Weather in %s: %.1f°C (Feels like %.1f°C, %s, Humidity %d%%)",
		data.Name, data.Main.Temp, data.Main.FeelsLike,
		data.Weather[0].Description, data.Main.Humidity,
	)
}

func main() {
	startNow := time.Now() // Track how long the program runs

	reader := bufio.NewReader(os.Stdin)

	// Ask user for city names
	fmt.Println("Enter city names separated by commas (e.g., Toronto, London, New York):")
	input, err := reader.ReadString('\n') //Reads user input
	if err != nil {
		log.Fatal(err)
	}

	input = strings.TrimSpace(input) // Remove newline/extra spaces

	// Split input into slice of cities
	cities := strings.Split(input, ",")

	// Channel to collect results from goroutines
	ch := make(chan string)
	var wg sync.WaitGroup

	// Launch a goroutine for each city
	for _, city := range cities {
		city = strings.TrimSpace(city) // Clean up spaces
		wg.Add(1)
		go fetchWeather(city, ch, &wg)
	}

	// Close channel when all goroutines are done
	go func() {
		wg.Wait()
		close(ch)
	}()

	// Print results from channel
	for result := range ch {
		fmt.Println(result)
	}

	// Print total time taken
	fmt.Println()
	fmt.Println("This operation took", time.Since(startNow))
}
