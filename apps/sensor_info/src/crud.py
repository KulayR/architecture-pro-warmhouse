from sqlalchemy.orm import Session
from . import models

def get_all_sensors(db: Session):
    return db.query(models.Sensor).all()

def get_sensor_by_id(db: Session, sensor_id: int):
    return db.query(models.Sensor).filter(models.Sensor.id == sensor_id).first()
