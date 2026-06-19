package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
)

type WeatherParams struct {
	City string `json:"city"`
}

func main() {
	ctx := context.Background()
	weatherTool := NewWeatherTool()

	cities := []string{"北京", "上海", "广州"}

	for _, city := range cities {
		params := WeatherParams{City: city}
		paramsJSON, _ := json.Marshal(params)

		result, err := weatherTool.InvokableRun(ctx, string(paramsJSON))
		if err != nil {
			log.Printf("查询失败: %v", err)
			continue
		}

		fmt.Printf("%s 天气: %s\\n", city, result)
	}
}
