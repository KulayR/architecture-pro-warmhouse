import datetime

from pydantic import BaseModel
from typing import Optional

class SensorCreate(BaseModel):
    name: str
    type: str
    location: Optional[str] = None
    unit: Optional[str] = None
    value: Optional[float] = None
    status: Optional[str] = "inactive"
    created_at: Optional[datetime.datetime] = None
    last_updated: Optional[datetime.datetime] = None

class SensorUpdateValue(BaseModel):
    value: Optional[float] = None
    status: Optional[str] = None

class SensorResponse(SensorCreate):
    id: int

    class Config:
        orm_mode = True
