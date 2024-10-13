const db = require('../connection');
const Video = require('../models/video');

class VideoRepository {
  async create(fileKey, userId, fileName) {
    const query = 'INSERT INTO videos (aws_key, user_id, name) VALUES ($1, $2, $3) RETURNING *';
    const values = [fileKey, userId, fileName];

    const result = await db.query(query, values);
    return Video.fromDb(result.rows[0]);
  }

  async findById(id) {
    const query = 'SELECT * FROM videos WHERE id = $1';
    const values = [id];

    const result = await db.query(query, values);
    return result.rows.length ? Video.fromDb(result.rows[0]) : null;
  }

  async update(id, fileKey, userId, fileName) {
    const query = 'UPDATE videos SET aws_key = $2, user_id = $3, name = $4 WHERE id = $1 RETURNING *';
    const values = [id, fileKey, userId, fileName];

    const result = await db.query(query, values);
    return result.rows.length ? Video.fromDb(result.rows[0]) : null;
  }

  async delete(id) {
    const query = 'DELETE FROM videos WHERE id = $1 RETURNING *';
    const values = [id];

    const result = await db.query(query, values);
    return result.rows.length ? Video.fromDb(result.rows[0]) : null;
  }
}

module.exports = new VideoRepository();