from typing import Dict, List, Optional, Any
from db.connection import DatabaseConnection
from db.model.video import Video

class VideoRepository:
    def __init__(self, db: DatabaseConnection):
        self.db = db

    def create_video(self, user_id: int, aws_key: str, name: str) -> Video:
        query = """
            INSERT INTO videos (user_id, aws_key, name)
            VALUES (%s, %s, %s)
            RETURNING id, user_id, aws_key, name;
        """
        with self.db.get_cursor() as cur:
            cur.execute(query, (user_id, aws_key, name))
            return Video.from_dict(cur.fetchone())

    def get_video(self, video_id: int) -> Optional[Video]:
        query = """
            SELECT id, user_id, aws_key, name
            FROM videos
            WHERE id = %s;
        """
        with self.db.get_cursor() as cur:
            cur.execute(query, (video_id,))
            result = cur.fetchone()
            return Video.from_dict(result) if result else None

    def get_videos(self, limit: int = 100, offset: int = 0) -> List[Video]:
        query = """
            SELECT id, user_id, aws_key, name
            FROM videos
            ORDER BY id
            LIMIT %s OFFSET %s;
        """
        with self.db.get_cursor() as cur:
            cur.execute(query, (limit, offset))
            return [Video.from_dict(row) for row in cur.fetchall()]

    def update_video(self, video_id: int, updates: Dict[str, Any]) -> Optional[Video]:
        allowed_fields = {'user_id', 'aws_key', 'name'}
        update_fields = {k: v for k, v in updates.items() if k in allowed_fields}
        
        if not update_fields:
            return None

        set_clause = ", ".join(f"{k} = %s" for k in update_fields)
        values = list(update_fields.values()) + [video_id]
        
        query = f"""
            UPDATE videos
            SET {set_clause}
            WHERE id = %s
            RETURNING id, user_id, aws_key, name;
        """
        
        with self.db.get_cursor() as cur:
            cur.execute(query, values)
            result = cur.fetchone()
            return Video.from_dict(result) if result else None

    def delete_video(self, video_id: int) -> bool:
        query = """
            DELETE FROM videos
            WHERE id = %s
            RETURNING id;
        """
        with self.db.get_cursor() as cur:
            cur.execute(query, (video_id,))
            return cur.fetchone() is not None
