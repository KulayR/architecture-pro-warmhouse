import datetime

from pydantic import BaseModel
from typing import Optional

class SensorBase(BaseModel):
    name: str
    type: str
    location: Optional[str] = None
    unit: Optional[str] = None
    value: Optional[float] = None
    status: Optional[str] = None
    created_at: Optional[datetime.datetime] = None
    last_updated: Optional[datetime.datetime] = None

class Sensor(SensorBase):
    id: int

    class Config:
        orm_mode = True
