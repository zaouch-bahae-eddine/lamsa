const fs = require('fs').promises;
const videoRepository = require('../services/db/repositories/videoRepository');


class VideoController {
    constructor(minioManager, queueManager) {
        this.videoManager = minioManager;
        this.queueManager = queueManager;

        // Bind the method to ensure it always has the correct 'this' context
        this.createVideo = this.createVideo.bind(this);
        this.getAllVideos = this.getAllVideos.bind(this);
        this.deleteVideo = this.deleteVideo.bind(this);
        this.transcribeVideo = this.transcribeVideo.bind(this);
    }


    async getAllVideos(req, res) {
        try {
            const videos = await this.videoManager.listVideos();
            res.json(videos);
        } catch (error) {
            console.error('Error listing videos:', error);
            res.status(500).send('Error listing videos');
        }
    }


    async createVideo(req, res, next) {
        if (!req.file) {
            return res.status(400).send('No video file uploaded.');
        }
      
        try {
            // Read file from disk
            const fileBuffer = await fs.readFile(req.file.path);
            
            // Upload to Minio
            const uploadResult = await this.videoManager.uploadVideo(fileBuffer, req.file.filename, req.file.size, req.file.mimetype);
            
            // Get a pre-signed URL for the uploaded video
            const url = await this.videoManager.getVideoUrl(uploadResult.fileName);

            // Save video metadata to database
            const video = await videoRepository.create(uploadResult.fileName, 1, req.file.filename);
    
            res.json({
                message: 'Video uploaded successfully',
                filename: uploadResult.fileName,
                url: url
            });
      
        } catch (error) {
            console.error('Error uploading video:', error);
            if (uploadResult && uploadResult.fileName) {
                // Delete video from Minio/db if an error occurs 
                try {
                    await this.videoManager.deleteVideo(uploadResult.fileName);
                    await videoRepository.delete({ fileKey: uploadResult.fileName });
                } catch (cleanupError) {
                    console.error('Error during cleanup:', cleanupError);
                }
            }
            return res.status(500).json({ message: 'Error on the server' });
        } finally {
            // Ensure local file is deleted even if an error occurred
            if (req.file && req.file.path) {
                try {
                    await fs.unlink(req.file.path);
                } catch (unlinkError) {
                    console.error('Error deleting local file:', unlinkError);
                }
            }
        }
    }


    async deleteVideo(req, res, next) {
        try {
            let result = await videoRepository.delete({ fileKey: req.params.filename });
            if(!result) {
              return res.json({ message: 'Video Not found', status: 404 });
            }
    
            let delRes = await this.videoManager.deleteVideo(req.params.filename);
            if(!delRes) {
              return res.json({ message: 'Video Not found', status: 404 });
            }
    
            return res.json({ message: 'Video deleted successfully', status: 200 });
        } catch (error) {
            console.error('Error deleting video:', error);
            return res.status(500).send('Error deleting video');
        }
    }

    async transcribeVideo(req, res) {
        // Implement video transcription here
        const videoLanguage = req.body.language;
        const videoId = req.body.videoId;
        
        await this.queueManager.publishMessage('video-transcription', JSON.stringify({ videoId, videoLanguage }));

        res.json({ message: 'Video transcription started' });

        const correlationId = Date.now().toString();

        try {
            await this.queueManager.publishMessage('transcription_requests', { audioUrl, correlationId });

            const resultPromise = new Promise((resolve, reject) => {
                const timeout = setTimeout(() => {
                    this.queueManager.cancelConsumer(correlationId);
                    reject(new Error('Transcription timed out'));
                }, 30000);

                this.queueManager.consumeMessages('transcription_results', (msg) => {
                    if (msg.correlationId === correlationId) {
                    clearTimeout(timeout);
                    this.queueManager.cancelConsumer(correlationId);
                    resolve(msg.result);
                    }
                }, correlationId);
            });

            const result = await resultPromise;
            res.json({ transcription: result });
        } catch (error) {
            console.error('Error:', error);
            res.status(error.statusCode || 500).json({ error: error.message });
        }

    }
}

module.exports = VideoController;
