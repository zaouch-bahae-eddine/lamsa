const express = require('express');
const app = express();
const multer = require('multer');

const publisher = require('./src/services/rabbitmq/publisher');
const MinioVideoManager = require('./src/services/minio/manager');

const upload = multer({ dest: 'uploads/' });

const config = {
  useSSL: false,
  endPoint: 'localhost',
  port: 9000,
  accessKey: 'admin',
  secretKey: 'password',
  bucketName: 'user-media'
};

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
    const uploadResult = await videoManager.uploadVideo(req.file.buffer, req.file.originalname, req.file.size);
    
    // Get a pre-signed URL for the uploaded video
    const url = await videoManager.getVideoUrl(uploadResult.fileName);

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
    res.send('Video deleted successfully');
  } catch (error) {
    console.error('Error deleting video:', error);
    res.status(500).send('Error deleting video');
  }
});

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => {
  console.log(`Server is running on port ${PORT}`);
});