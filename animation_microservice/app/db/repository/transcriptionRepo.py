from typing import Dict, List, Optional, Any, Union
from db.connection import DatabaseConnection
from db.model.transcription import Transcription, Transcript
import json


class TranscriptionRepository:
    def __init__(self, db: DatabaseConnection):
        self.db = db

    def create_transcription(self, video_id: int, lang: str, transcript: Union[Dict, Transcript], chunk_id: int) -> Transcription:
        if isinstance(transcript, Transcript):
            transcript_dict = {
                'is_final': transcript.is_final,
                'text': transcript.text,
                'speech': {
                    'confidence': transcript.speech.confidence,
                    'tokens': [
                        {
                            'confidence': token.confidence,
                            'start': token.start,
                            'end': token.end,
                            'token': token.token
                        }
                        for token in transcript.speech.tokens
                    ]
                }
            }
        else:
            transcript_dict = transcript

        query = """
            INSERT INTO transcriptions (video_id, lang, transcript, chunk_id)
            VALUES (%s, %s, %s, %s)
            RETURNING id, video_id, lang, transcript, chunk_id;
        """
        with self.db.get_cursor() as cur:
            cur.execute(query, (video_id, lang, json.dumps(transcript_dict), chunk_id))
            return Transcription.from_dict(cur.fetchone())

    def get_transcription(self, transcription_id: int) -> Optional[Transcription]:
        query = """
            SELECT id, video_id, lang, transcript, chunk_id
            FROM transcriptions
            WHERE id = %s;
        """
        with self.db.get_cursor() as cur:
            cur.execute(query, (transcription_id,))
            result = cur.fetchone()
            return Transcription.from_dict(result) if result else None

    def get_video_transcriptions(self, video_id: int, limit: int = 100, offset: int = 0) -> List[Transcription]:
        query = """
            SELECT id, video_id, lang, transcript, chunk_id
            FROM transcriptions
            WHERE video_id = %s
            ORDER BY chunk_id
            LIMIT %s OFFSET %s;
        """
        with self.db.get_cursor() as cur:
            cur.execute(query, (video_id, limit, offset))
            return [Transcription.from_dict(row) for row in cur.fetchall()]

    def update_transcription(self, transcription_id: int, updates: Dict[str, Any]) -> Optional[Transcription]:
        allowed_fields = {'lang', 'transcript', 'chunk_id'}
        update_fields = {k: v for k, v in updates.items() if k in allowed_fields}
        
        if not update_fields:
            return None

        if 'transcript' in update_fields:
            if isinstance(update_fields['transcript'], Transcript):
                update_fields['transcript'] = update_fields['transcript'].to_dict()
            update_fields['transcript'] = json.dumps(update_fields['transcript'])

        set_clause = ", ".join(f"{k} = %s" for k in update_fields)
        values = list(update_fields.values()) + [transcription_id]
        
        query = f"""
            UPDATE transcriptions
            SET {set_clause}
            WHERE id = %s
            RETURNING id, video_id, lang, transcript, chunk_id;
        """
        
        with self.db.get_cursor() as cur:
            cur.execute(query, values)
            result = cur.fetchone()
            return Transcription.from_dict(result) if result else None

    def delete_transcription(self, transcription_id: int) -> bool:
        query = """
            DELETE FROM transcriptions
            WHERE id = %s
            RETURNING id;
        """
        with self.db.get_cursor() as cur:
            cur.execute(query, (transcription_id,))
            return cur.fetchone() is not None
