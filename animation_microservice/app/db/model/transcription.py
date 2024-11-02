from dataclasses import dataclass
from typing import Dict, List, Optional, Any, Union
import json
from db.connection import DatabaseConnection

@dataclass
class TranscriptToken:
    confidence: float
    start: int
    end: int
    token: str

    @classmethod
    def from_dict(cls, data: Dict) -> 'TranscriptToken':
        return cls(
            confidence=data['confidence'],
            start=data['start'],
            end=data['end'],
            token=data['token']
        )

@dataclass
class Speech:
    confidence: float
    tokens: List[TranscriptToken]

    @classmethod
    def from_dict(cls, data: Dict) -> 'Speech':
        return cls(
            confidence=data['confidence'],
            tokens=[TranscriptToken.from_dict(token) for token in data['tokens']]
        )

@dataclass
class Transcript:
    is_final: bool
    text: str
    speech: Speech

    @classmethod
    def from_dict(cls, data: Dict) -> 'Transcript':
        return cls(
            is_final=data['is_final'],
            text=data['text'],
            speech=Speech.from_dict(data['speech'])
        )

@dataclass
class Transcription:
    id: int
    video_id: int
    lang: str
    transcript: List[Transcript]  # Changed to List[Transcript]
    chunk_id: int

    @classmethod
    def from_dict(cls, data: Dict) -> 'Transcription':
        transcript_data = data['transcript']
        if isinstance(transcript_data, str):
            transcript_data = json.loads(transcript_data)
        
        # Handle list of transcripts
        transcripts = [Transcript.from_dict(t) for t in transcript_data]
        
        return cls(
            id=data['id'],
            video_id=data['video_id'],
            lang=data['lang'],
            transcript=transcripts,
            chunk_id=data['chunk_id']
        )

    def to_dict(self) -> Dict:
        return {
            'id': self.id,
            'video_id': self.video_id,
            'lang': self.lang,
            'transcript': [
                {
                    'is_final': t.is_final,
                    'text': t.text,
                    'speech': {
                        'confidence': t.speech.confidence,
                        'tokens': [
                            {
                                'confidence': token.confidence,
                                'start': token.start,
                                'end': token.end,
                                'token': token.token
                            }
                            for token in t.speech.tokens
                        ]
                    }
                }
                for t in self.transcript
            ],
            'chunk_id': self.chunk_id
        }

class TranscriptionRepository:
    def __init__(self, db: DatabaseConnection):
        self.db = db

    def create_transcription(self, video_id: int, lang: str, transcript: Union[List[Dict], List[Transcript]], chunk_id: int) -> Transcription:
        if all(isinstance(t, Transcript) for t in transcript):
            transcript_list = [
                {
                    'is_final': t.is_final,
                    'text': t.text,
                    'speech': {
                        'confidence': t.speech.confidence,
                        'tokens': [
                            {
                                'confidence': token.confidence,
                                'start': token.start,
                                'end': token.end,
                                'token': token.token
                            }
                            for token in t.speech.tokens
                        ]
                    }
                }
                for t in transcript
            ]
        else:
            transcript_list = transcript

        query = """
            INSERT INTO transcriptions (video_id, lang, transcript, chunk_id)
            VALUES (%s, %s, %s, %s)
            RETURNING id, video_id, lang, transcript, chunk_id;
        """
        with self.db.get_cursor() as cur:
            cur.execute(query, (video_id, lang, json.dumps(transcript_list), chunk_id))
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
            if isinstance(update_fields['transcript'], list) and all(isinstance(t, Transcript) for t in update_fields['transcript']):
                update_fields['transcript'] = [t.to_dict() for t in update_fields['transcript']]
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