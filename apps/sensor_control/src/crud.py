from sqlalchemy.orm import Session
from . import models, schemas

def create_sensor(db: Session, sensor_data: schemas.SensorCreate):
    sensor = models.Sensor(**sensor_data.dict())
    db.add(sensor)
    db.commit()
    db.refresh(sensor)
    return sensor

def update_sensor_value(db: Session, sensor_id: int, update_data: schemas.SensorUpdateValue):
    sensor = db.query(models.Sensor).filter(models.Sensor.id == sensor_id).first()
    if not sensor:
        return None

    if update_data.value is not None:
        sensor.value = update_data.value
    if update_data.status is not None:
        sensor.status = update_data.status

    db.commit()
    db.refresh(sensor)
    return sensor
