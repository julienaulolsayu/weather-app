package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// WeatherResponse holds the structure of the API response
type WeatherResponse struct {
	Name string `json:"name"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Sys struct {
		Country string `json:"country"`
	} `json:"sys"`
}

func getWeather(city string, apiKey string) (*WeatherResponse, error) {
	city = strings.ReplaceAll(city, " ", "+")
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", city, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("city not found or invalid API key")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	var weather WeatherResponse
	err = json.Unmarshal(body, &weather)
	if err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return &weather, nil
}

func displayWeather(w *WeatherResponse) {
	fmt.Println("=========================================")
	fmt.Printf("  Weather in %s, %s\n", w.Name, w.Sys.Country)
	fmt.Println("=========================================")
	fmt.Printf("  Condition   : %s\n", strings.Title(w.Weather[0].Description))
	fmt.Printf("  Temperature : %.1f°C\n", w.Main.Temp)
	fmt.Printf("  Feels Like  : %.1f°C\n", w.Main.FeelsLike)
	fmt.Printf("  Humidity    : %d%%\n", w.Main.Humidity)
	fmt.Printf("  Wind Speed  : %.1f m/s\n", w.Wind.Speed)
	fmt.Println("=========================================")
}

func main() {
	apiKey := "337223acc4b703e64c7c908d48a89cdc"

	fmt.Println("🌤️  Go Weather App")
	fmt.Println("-----------------------------------------")

	for {
		fmt.Print("Enter city name (or 'exit' to quit): ")
		var city string
		fmt.Scanln(&city)

		if strings.ToLower(city) == "exit" {
			fmt.Println("Goodbye! 👋")
			os.Exit(0)
		}

		if city == "" {
			fmt.Println("Please enter a valid city name.")
			continue
		}

		weather, err := getWeather(city, apiKey)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			continue
		}

		displayWeather(weather)
		fmt.Println()
	}
}
