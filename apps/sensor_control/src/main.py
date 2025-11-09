from fastapi import FastAPI, Depends, HTTPException
from sqlalchemy.orm import Session
from . import db, crud, schemas

app = FastAPI(title="Sensor Control Service")

def get_db():
    database = db.SessionLocal()
    try:
        yield database
    finally:
        database.close()

@app.get("/health", summary="Service health check")
def health_check():
    return {"status": "ok", "service": "sensor-control"}

@app.post("/sensors", response_model=schemas.SensorResponse, status_code=201, summary="Create a new sensor")
def create_sensor(sensor: schemas.SensorCreate, db: Session = Depends(get_db)):
    try:
        new_sensor = crud.create_sensor(db, sensor)
        return new_sensor
    except Exception as e:
        raise HTTPException(status_code=400, detail=f"Error creating sensor: {e}")

@app.patch("/sensors/{sensor_id}/value", response_model=schemas.SensorResponse, summary="Update sensor value or status")
def update_sensor_value(sensor_id: int, update: schemas.SensorUpdateValue, db: Session = Depends(get_db)):
    sensor = crud.update_sensor_value(db, sensor_id, update)
    if not sensor:
        raise HTTPException(status_code=404, detail="Sensor not found")
    return sensor
