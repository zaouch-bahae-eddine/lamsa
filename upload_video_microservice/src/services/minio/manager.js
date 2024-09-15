// todo - singleton for minio client
const minioClient = new Minio.Client({
    endPoint: process.env.MINIO_ENDPOINT,
    port: parseInt(process.env.MINIO_PORT),
    useSSL: false,
    accessKey: process.env.MINIO_ACCESS_KEY,
    secretKey: process.env.MINIO_SECRET_KEY
});

const getObject = async (bucketName, objectName) => {
    try {
        const stream = await minioClient.getObject(bucketName, objectName);
        return stream;
    } catch (err) {
        return null;
    }
};

const uploadObject = async (bucketName, objectName, filePath) => {
    try {
        await minioClient.fPutObject(bucketName, objectName, filePath);
        return true;
    } catch (err) {
        return false;
    }
};

const removeObject = async (bucketName, objectName) => {
    try {
        await minioClient.removeObject(bucketName, objectName);
        return true;
    } catch (err) {
        return false;
    }
};

module.exports = {
    getObject,
    uploadObject,
    removeObject,
}