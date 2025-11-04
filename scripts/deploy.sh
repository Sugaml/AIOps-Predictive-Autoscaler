#!/bin/bash
kubectl apply -f k8s-manifests/metrics-collector-deployment.yaml
kubectl apply -f prediction-service/kserve_model.yaml
kubectl apply -f k8s-manifests/autoscaler-deployment.yaml
