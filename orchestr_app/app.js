const express = require('express');
const app = express();
const multer = require('multer');
const fs = require('fs').promises;
const path = require('path');
const cors = require('cors');
const db = require('./src/services/db/connection');
const videoRepository = require('./src/services/db/repositories/videoRepository');

// const corsOptions = {
//   origin: 'http://localhost:3000', // Replace with your frontend URL
//   optionsSuccessStatus: 200
// };
app.use(cors());

const publisher = require('./src/services/rabbitmq/publisher');
const MinioVideoManager = require('./src/services/minio/manager');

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
1728816958502

const videoManager = new MinioVideoManager(config);
videoManager.initialize().catch((err) => {
  console.error(err);
  process.exit(1);
});

app.get('/', function (req, res) {
  res.send('Hello Worldd!');
  publisher.publishMessage('video_queue', 'Hello from Chef orchester!');
});

app.post('/upload', upload.single('video'), async (req, res) => {
  if (!req.file) {
    return res.status(400).send('No video file uploaded.');
  }

  try {
    // Read file from disk
    const fileBuffer = await fs.readFile(req.file.path);
    
    // Upload to Minio
    const uploadResult = await videoManager.uploadVideo(fileBuffer, req.file.filename, req.file.size, req.file.mimetype);
    
    // Get a pre-signed URL for the uploaded video
    const url = await videoManager.getVideoUrl(uploadResult.fileName);

    // Save video metadata to database
    const video = await videoRepository.create(uploadResult.fileName, 1, req.file.filename);

     // Delete file from local storage
     await fs.unlink(req.file.path);

    res.json({
      message: 'Video uploaded successfully',
      filename: uploadResult.fileName,
      url: url
    });

  } catch (error) {
    console.error('Error uploading video:', error);
    res.status(500).send('Error uploading video');
  }
});

app.get('/videos', async (req, res) => {
  try {
    const videos = await videoManager.listVideos();
    res.json(videos);
  } catch (error) {
    console.error('Error listing videos:', error);
    res.status(500).send('Error listing videos');
  }
});

app.delete('/videos/:filename', async (req, res) => {
  try {
    await videoManager.deleteVideo(req.params.filename);
    res.json({ message: 'Video deleted successfully', status: 200 });
  } catch (error) {
    console.error('Error deleting video:', error);
    res.status(500).send('Error deleting video');
  }
});

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => {
  console.log(`Server is running on port ${PORT}`);
});