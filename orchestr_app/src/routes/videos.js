const express = require('express');
const VideoController = require('../controllers/videoController');
const multer = require('multer');
const MinioVideoManager = require('../services/minio/manager');
const path = require('path');
const RabbitMQManager = require('../services/rabbitmq/manager');
const storage = multer.diskStorage({
    destination: function (req, file, cb) {
        cb(null, 'uploads/') // Ensure this directory exists
    },
    filename: function (req, file, cb) {
        cb(null, file.fieldname + '-' + Date.now() + path.extname(file.originalname))
    }
});
  
const upload = multer({ 
    storage: storage,
    limits: {
        fileSize: 10 * 1024 * 1024, // Limit file size to 10MB
    }
});

const config = {
    useSSL: false,
    endPoint: 'localhost',
    port: 9000,
    accessKey: 'admin',
    secretKey: 'password',
    bucketName: 'user-media'
};

async function setupRoutes() {
    const videoManager = new MinioVideoManager(config);
    await videoManager.initialize().catch((err) => {
        console.error(err);
        process.exit(1);
    });

    const rabbitMQ = new RabbitMQManager({
        url: 'amqp://admin:password@localhost:5672/'
    });

    await rabbitMQ.connect().catch((err) => {
        console.error(err);
        process.exit(1);
    });
    
    const router = express.Router();
    
    const videoController = new VideoController(videoManager, rabbitMQ);
    router.get('/', videoController.getAllVideos);
    router.post('/',upload.single('video'), videoController.createVideo);
    router.delete('/:filename', videoController.deleteVideo);

    return router;
}


module.exports = setupRoutes;
