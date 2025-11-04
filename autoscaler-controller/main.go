package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func getPredictedLoad(current float64) float64 {
	resp, err := http.Get(fmt.Sprintf("http://predictive-autoscaler-predictor.default/v1/models/predictive-autoscaler:predict?instances=[%f]", current))
	if err != nil {
		fmt.Println("Prediction error:", err)
		return current
	}
	defer resp.Body.Close()

	var result map[string][]float64
	json.NewDecoder(resp.Body).Decode(&result)
	if len(result["predictions"]) > 0 {
		return result["predictions"][0]
	}
	return current
}

func scaleDeployment(clientset *kubernetes.Clientset, namespace, name string, replicas int32) {
	deploy, err := clientset.AppsV1().Deployments(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		fmt.Println("Error fetching deployment:", err)
		return
	}
	deploy.Spec.Replicas = &replicas
	_, err = clientset.AppsV1().Deployments(namespace).Update(context.TODO(), deploy, metav1.UpdateOptions{})
	if err != nil {
		fmt.Println("Error scaling deployment:", err)
		return
	}
	fmt.Println("Scaled deployment", name, "to", replicas, "replicas")
}

func main() {
	config, _ := rest.InClusterConfig()
	clientset, _ := kubernetes.NewForConfig(config)

	for {
		currentCPU := 0.5 // Replace with real metric from Prometheus
		predictedCPU := getPredictedLoad(currentCPU)
		replicas := int32(predictedCPU*10) + 1 // Simple scaling logic
		scaleDeployment(clientset, "default", "my-app", replicas)
		time.Sleep(60 * time.Second)
	}
}
