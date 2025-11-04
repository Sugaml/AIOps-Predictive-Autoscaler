while true; do
  curl http://my-app-service.default.svc.cluster.local:8080
  sleep 0.1
done
