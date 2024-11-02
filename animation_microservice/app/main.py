from core.subtitle.formater import StyleConfig, TextSegmenter, Transcription
from db.connection import DatabaseConnection
from dotenv import load_dotenv
import os
from db.repository.videoRepo import VideoRepository
from db.repository.transcriptionRepo import TranscriptionRepository
from typing import List

def main():
    # Load environment variables
    load_dotenv()

    # Db connection
    db = DatabaseConnection(dbname=os.getenv('DB_NAME'), user=os.getenv('DB_USER'), password=os.getenv('DB_PASSWORD'), host=os.getenv('DB_HOST'), port=os.getenv('DB_PORT'))
    # Create repositories
    video_repo = VideoRepository(db)
    transcription_repo = TranscriptionRepository(db)


    transcriptions: List[Transcription] = transcription_repo.get_video_transcriptions(39)
    # Create style configuration
    style = StyleConfig(
        font_family="Amiri-Regular",
        font_size=24,
        font_weight="normal",
        font_style="normal",
        space_between_words=5,
        orientation="rtl"
    )

    # Initialize segmenter
    segmenter = TextSegmenter()

    # Segment by sentence
    sentence_segments = segmenter.segment_by_sentence(
        transcription=transcriptions,
        style=style,
        max_width=500
    )
    for segment in sentence_segments:
        print(segment.lines)

    # Or segment by words
    word_segments = segmenter.segment_by_words(
        transcription=transcriptions,
        style=style,
        max_width=500,
        words_per_segment=3
    )

    for segment in word_segments:
        print(segment.lines)
        
if __name__ == "__main__":
    main()


