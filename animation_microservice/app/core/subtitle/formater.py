from dataclasses import dataclass
from typing import List
from PIL import ImageFont
from arabic_reshaper import arabic_reshaper
from bidi.algorithm import get_display
from db.model.transcription import Transcription


@dataclass
class Token:
    start_time: int
    end_time: int
    width: int
    text: str

@dataclass
class LineSegment:
    start_time: int
    end_time: int
    lines: List[List[Token]]
    lines_width: List[int]

@dataclass
class StyleConfig:
    font_family: str
    font_size: int
    font_weight: str  # 'normal', 'bold'
    font_style: str   # 'normal', 'italic'
    space_between_words: int
    orientation: str  # 'ltr', 'rtl'


class TextSegmenter:
    def __init__(self):
        self._font_cache = {}
        self.end_time = 0

    def _get_font(self, style: StyleConfig) -> ImageFont.FreeTypeFont:
        """Get or create a font instance with the given style."""
        cache_key = (
            style.font_family,
            style.font_size,
            style.font_weight,
            style.font_style
        )
        
        if cache_key not in self._font_cache:
            try:
                font_path = f"app/fonts/ar/{style.font_family}"
                if style.font_weight == 'bold' and style.font_style == 'italic':
                    font_path += "-BoldItalic"
                elif style.font_weight == 'bold':
                    font_path += "-Bold"
                elif style.font_style == 'italic':
                    font_path += "-Italic"
                    
                font_path += ".ttf"
                print(font_path)
                self._font_cache[cache_key] = ImageFont.truetype(
                    font_path, 
                    size=style.font_size
                )
            except Exception as e:
                raise ValueError(f"Font loading error: {e}")
            
        return self._font_cache[cache_key]

    def _measure_text_width(self, text: str, font: ImageFont.FreeTypeFont) -> int:
        """Measure the width of text with the given font."""
        try:
            bbox = font.getbbox(text)
            return bbox[2] - bbox[0]
        except Exception as e:
            raise ValueError(f"Text measurement error: {e}")

    def _shape_arabic_text(self, text: str) -> str:
        """Shape Arabic text if needed."""
        try:
            reshaped_text = arabic_reshaper.reshape(text)
            return get_display(reshaped_text)
        except Exception as e:
            raise ValueError(f"Arabic text shaping error: {e}")

    def segment_by_sentence(
        self,
        transcription: Transcription,
        style: StyleConfig,
        max_width: int
    ) -> List[LineSegment]:
        """
        Segment text by sentences, considering style and max width.
        """
        segments: List[LineSegment] = []
        font = self._get_font(style)
        for t in transcription:
            for transcript in t.transcript:
                # Split text into sentences
                sentences = transcript.text.split('.')
                next_start_index = 0

                for sentence in sentences:
                    if not sentence.strip():
                        continue

                    # Create new segment for the sentence
                    segment_index = len(segments)
                    segments.append(LineSegment(
                        start_time=self.end_time + transcript.speech.tokens[next_start_index].start,
                        end_time=0,  # Will be set later
                        lines=[[]], # Start with one empty line
                        lines_width=[0]  # Start with zero width
                    ))

                    current_line_width = 0
                    line_index = 0

                    # Process tokens in the sentence
                    for token in transcript.speech.tokens[next_start_index:]:
                        text = token.token
                        
                        # Handle Arabic text if needed
                        if style.orientation == 'rtl':
                            text = self._shape_arabic_text(text)

                        # Measure token width
                        token_width = self._measure_text_width(text, font)
                        
                        # Check if we need a new line
                        if current_line_width + token_width + style.space_between_words > max_width:
                            line_index += 1
                            segments[segment_index].lines.append([])
                            segments[segment_index].lines_width.append(0)
                            current_line_width = 0

                        # Add token to current line
                        new_token = Token(
                            start_time=self.end_time + token.start,
                            end_time=self.end_time + token.end,
                            width=token_width,
                            text=text
                        )
                        
                        segments[segment_index].lines[line_index].append(new_token)
                        current_line_width += token_width + style.space_between_words
                        segments[segment_index].lines_width[line_index] = current_line_width
                        
                        next_start_index += 1
                        
                        # Check if this is the last word of the sentence
                        if token.token.strip() == sentence.split()[-1].strip():
                            segments[segment_index].end_time = self.end_time + token.end
                            break

                # Update total end time
                last_token = transcript.speech.tokens[-1]
                self.end_time += last_token.end

        return segments

    def segment_by_words(
        self,
        transcription: Transcription,
        style: StyleConfig,
        max_width: int,
        words_per_segment: int
    ) -> List[LineSegment]:
        """
        Segment text by fixed number of words, considering style and max width.
        """
        segments: List[LineSegment] = []
        font = self._get_font(style)
        
        token_index = -1
        segment_index = -1
        line_index = 0
        current_line_width = 0
        for t in transcription:
            for transcript in t.transcript:
                for token in transcript.speech.tokens:
                    token_index += 1
                    text = token.token

                    # Handle Arabic text if needed
                    if style.orientation == 'rtl':
                        text = self._shape_arabic_text(text)

                    # Measure token width
                    token_width = self._measure_text_width(text, font)

                    # Create new segment if needed
                    if token_index % words_per_segment == 0:
                        segment_index += 1
                        segments.append(LineSegment(
                            start_time=self.end_time + token.start,
                            end_time=0,
                            lines=[[]],
                            lines_width=[0]
                        ))
                        line_index = 0
                        current_line_width = 0

                    # Check if we need a new line
                    if current_line_width + token_width + style.space_between_words > max_width:
                        line_index += 1
                        if line_index >= len(segments[segment_index].lines):
                            segments[segment_index].lines.append([])
                            segments[segment_index].lines_width.append(0)
                        current_line_width = 0

                    # Add token to current line
                    new_token = Token(
                        start_time=self.end_time + token.start,
                        end_time=self.end_time + token.end,
                        width=token_width,
                        text=text
                    )
                    
                    segments[segment_index].lines[line_index].append(new_token)
                    segments[segment_index].end_time = self.end_time + token.end
                    current_line_width += token_width + style.space_between_words
                    segments[segment_index].lines_width[line_index] = current_line_width

                # Update total end time
                last_token = transcript.speech.tokens[-1]
                self.end_time += last_token.end

        return segments