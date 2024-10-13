const Minio = require('minio');

class MinioVideoManager {
  constructor(config) {
    this.minioClient = new Minio.Client({
      endPoint: config.endPoint,
      port: config.port,
      accessKey: config.accessKey,
      secretKey: config.secretKey,
      useSSL: config.useSSL
    });
    this.bucketName = config.bucketName;
  }

  async initialize() {
    const bucketExists = await this.minioClient.bucketExists(this.bucketName);
    if (!bucketExists) {
      await this.minioClient.makeBucket(this.bucketName);
      console.log(`Bucket '${this.bucketName}' created successfully`);
    }
  }

  async uploadVideo(fileBuffer, fileName, fileSize, mimeType) {
    return new Promise((resolve, reject) => {
      this.minioClient.putObject(this.bucketName, fileName, fileBuffer, fileSize, {'Content-Type': mimeType}, (err, etag) => {
        if (err) {
          reject(err);
        } else {
          resolve({ fileName, etag });
        }
      });
    });
  }

  async getVideoUrl(objectName, expiryInSeconds = 60 * 60) {
    return await this.minioClient.presignedGetObject(this.bucketName, objectName, expiryInSeconds);
  }

  async listVideos() {
    const objectsStream = this.minioClient.listObjects(this.bucketName, '', true);
    const objects = [];

    return new Promise((resolve, reject) => {
      objectsStream.on('data', (obj) => {
        objects.push(obj);
      });
      objectsStream.on('error', reject);
      objectsStream.on('end', () => {
        resolve(objects);
      });
    });
  }

  async deleteVideo(objectName) {
    return new Promise((resolve, reject) => {
      this.minioClient.removeObject(this.bucketName, objectName, (err) => {
        if (err) {
          console.log('Error deleting video:', err);
          reject(false);
        } else {
          resolve(true);
        }
      });
    });
  }
}

module.exports = MinioVideoManager;