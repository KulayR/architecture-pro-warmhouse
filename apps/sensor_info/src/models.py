from sqlalchemy import Column, Integer, String, Numeric, TIMESTAMP, func
from .db import Base

class Sensor(Base):
    __tablename__ = "sensors"

    id = Column(Integer, primary_key=True, index=True)
    name = Column(String(100), nullable=False)
    type = Column(String(50), nullable=False)
    location = Column(String(100))
    unit = Column(String(20))
    value = Column(Numeric)
    status = Column(String(20))
    created_at = Column(TIMESTAMP, server_default=func.now())
    last_updated = Column(TIMESTAMP, server_default=func.now(), onupdate=func.now())
