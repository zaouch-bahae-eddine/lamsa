from dataclasses import dataclass
from typing import Dict

@dataclass
class Video:
    id: int
    user_id: int
    aws_key: str
    name: str

    @classmethod
    def from_dict(cls, data: Dict) -> 'Video':
        return cls(
            id=data['id'],
            user_id=data['user_id'],
            aws_key=data['aws_key'],
            name=data['name']
        )
