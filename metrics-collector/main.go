package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type PrometheusResponse struct {
	Data struct {
		Result []struct {
			Value [2]interface{} `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

func getCPUUsage() (float64, error) {
	resp, err := http.Get("http://prometheus-server/api/v1/query?query=avg(rate(container_cpu_usage_seconds_total[5m]))")
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var result PrometheusResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if len(result.Data.Result) == 0 {
		return 0, fmt.Errorf("no data found")
	}

	value := result.Data.Result[0].Value[1].(string)
	var cpuUsage float64
	fmt.Sscanf(value, "%f", &cpuUsage)
	return cpuUsage, nil
}

func main() {
	cpu, err := getCPUUsage()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Current CPU usage:", cpu)
	// In real scenario, send to prediction service or message queue
}
