import os
from contextlib import contextmanager
from concurrent.futures import ThreadPoolExecutor
from typing import List
import moviepy.editor as mp
from animation_microservice.app.db.model.transcription import Segment
from animation.effects import get_animation_effect

class VideoProcessor:
    def __init__(self, max_workers: int = 3):
        self.max_workers = max_workers

    @contextmanager
    def cleanup(self, *files):
        try:
            yield
        finally:
            for file in files:
                if os.path.exists(file):
                    os.remove(file)

    async def process_video(self, 
                          video_path: str, 
                          segments: List[Segment],
                          output_path: str):
        """Process video with parallel segment rendering"""
        video = mp.VideoFileClip(video_path)
        
        # Process segments in parallel
        with ThreadPoolExecutor(max_workers=self.max_workers) as executor:
            futures = []
            for segment in segments:
                future = executor.submit(
                    self._process_segment,
                    video,
                    segment
                )
                futures.append(future)
            
            # Combine all processed segments
            final_clip = self._combine_segments(
                video, 
                [f.result() for f in futures]
            )
            
        # Write final video
        final_clip.write_videofile(
            output_path,
            codec='libx264',
            audio_codec='aac'
        )

    def _process_segment(self, 
                        video: mp.VideoFileClip, 
                        segment: Segment) -> mp.CompositeVideoClip:
        """Process a single segment with its styles and animations"""
        clips = []
        
        for line in segment.lines:
            for token in line.tokens:
                # Create text clip with style
                txt_clip = self._create_styled_text_clip(token)
                
                # Apply animation if present
                if token.animation:
                    animation_effect = get_animation_effect(
                        token.animation.type)
                    txt_clip = animation_effect.apply(
                        txt_clip, 
                        token.animation.properties
                    )
                
                clips.append(txt_clip)
        
        return mp.CompositeVideoClip([video] + clips)
