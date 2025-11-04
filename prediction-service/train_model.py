from sklearn.linear_model import LinearRegression
import joblib
import numpy as np

# Dummy CPU load data (replace with Prometheus metrics for real scenario)
X = np.arange(0, 100).reshape(-1,1)
y = np.sin(X / 10) + 0.5 * np.random.rand(100)

model = LinearRegression().fit(X, y)
joblib.dump(model, "model.joblib")
print("Model saved as model.joblib")
