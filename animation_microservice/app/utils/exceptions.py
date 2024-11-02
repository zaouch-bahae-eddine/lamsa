class VideoProcessingError(Exception):
    def __init__(self, stage, details):
        self.stage = stage
        self.details = details
        super().__init__(f"Error in {stage}: {details}")