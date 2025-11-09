from fastapi import FastAPI, Depends, HTTPException
from sqlalchemy.orm import Session
from . import db, crud, schemas

app = FastAPI(title="Sensor Info Service")

def get_db():
    database = db.SessionLocal()
    try:
        yield database
    finally:
        database.close()

@app.get("/health", tags=["System"])
def health_check():
    return {"status": "ok", "service": "sensor-info-service"}

@app.get("/sensors", response_model=list[schemas.Sensor])
def get_sensors(database: Session = Depends(get_db)):
    return crud.get_all_sensors(database)

@app.get("/sensors/{sensor_id}", response_model=schemas.Sensor)
def get_sensor(sensor_id: int, database: Session = Depends(get_db)):
    sensor = crud.get_sensor_by_id(database, sensor_id)
    if not sensor:
        raise HTTPException(status_code=404, detail="Sensor not found")
    return sensor
