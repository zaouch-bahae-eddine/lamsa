const fs = require('fs').promises;
const videoRepository = require('../services/db/repositories/videoRepository');
const { v4: uuidv4 } = require('uuid');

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
            
            console.log('Video uploaded:', req.body.language, video);
            
            // push message to RabbitMQ
            await this.transcribeVideo(video.id,  req.body.language);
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

    async transcribeVideo(videoId, videoLanguage) {       
        
        try {
            const correlationId = uuidv4();
            
            await this.queueManager.publishMessage('orchester_req_video_transcribe_queue', JSON.stringify({ videoId, lang: videoLanguage, correlationId }));

            const resultPromise = new Promise((resolve, reject) => {
                const timeout = setTimeout(() => {
                    this.queueManager.cancelConsumer(correlationId);
                    reject(new Error('Transcription timed out'));
                }, 300000);

                this.queueManager.consumeMessages('transcription_results_queue', (msg) => {
                    console.log('[toto]Received message:', msg);
                    if (msg.CorrelationId === correlationId) {
                        clearTimeout(timeout);
                        this.queueManager.cancelConsumer(correlationId);
                        console.log('Received transcription:', msg);
                        resolve(msg);
                    }
                }, correlationId);
            });

            const result = await resultPromise.catch((error) => {
                console.error('Error:', error);
                return res.json({ transcription: false, status: 500 });
            });
            return res.json({ transcription: result });
        } catch (error) {
            console.error('Error:', error);
            res.status(error.statusCode || 500).json({ error: error.message });
        }

    }
}

module.exports = VideoController;
