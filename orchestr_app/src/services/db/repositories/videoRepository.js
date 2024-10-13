const db = require('../connection');
const Video = require('../models/video');

class VideoRepository {
  async create(fileKey, userId, fileName) {
    console.log('******Creating video:', fileKey, userId, fileName);
    const query = 'INSERT INTO videos (aws_key, user_id, name) VALUES ($1, $2, $3) RETURNING *';
    const values = [fileKey, userId, fileName];

    const result = await db.query(query, values);
    console.log('result:', result.rows[0]);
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


  async delete(where) {
    if(!where || Object.keys(where).length === 0) {
      throw new Error('No filter provided for delete operation');
    }

    let query = 'DELETE FROM videos WHERE 1=1';
    let i = 1;
    const values = [];
    
    if (where.id !== undefined) {
      query += ' AND id  = $' + i++;
      values.push(where.id);
    }
    if (where.fileKey !== undefined) {
      query += ' AND aws_key = $' + i++;
      values.push(where.fileKey);
    }
    query += ' RETURNING *';

    try {
      const result = await db.query(query, values);
      return result.rows.length ? Video.fromDb(result.rows[0]) : null;
    } catch (error) {
      console.error('Error deleting video:', error);
      throw error;
    }
  }
}

module.exports = new VideoRepository();
