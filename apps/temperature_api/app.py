from flask import Flask, jsonify, request
import random
from datetime import datetime

app = Flask(__name__)

@app.route("/temperature", defaults={"sensor_id": None})
@app.route("/temperature/<sensor_id>")
def temperature(sensor_id):
    location = request.args.get("location")

    # If no location is provided, derive based on sensor ID
    if location == "":
        match sensor_id:
            case "1":
                location = "Living Room"
            case "2":
                location = "Bedroom"
            case "3":
                location = "Kitchen"
            case _:
                location = "Unknown"

    # If no sensor ID is provided, derive based on location
    if sensor_id == "":
        match location:
            case "Living Room":
                sensor_id = "1"
            case "Bedroom":
                sensor_id = "2"
            case "Kitchen":
                sensor_id = "3"
            case _:
                sensor_id = "0"

    return jsonify({
        "value": round(random.uniform(18.0, 28.0), 1),
        "unit": "°C",
        "timestamp": datetime.utcnow().isoformat() + "Z",
        "location": location,
        "status": "active",
        "sensor_id": sensor_id,
        "sensor_type": "temperature",
        "description": "Simulated temperature sensor"
    })

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8081)
