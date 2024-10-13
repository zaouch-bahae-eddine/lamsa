class Video {
    constructor(id, fileKey, userId, fileName) {
      this.id = id;
      this.awsKey = fileKey;
      this.userId = userId;
      this.name = fileName;
    }
  
    static fromDb(row) {
      return new Video(row.id, row.aws_key, row.user_id, row.name);
    }
  }
  
  module.exports = Video;