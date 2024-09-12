const express = require('express');
const router = express.Router();
const uploadController = require('../controllers/uploadController');

// Define routes
router.post('/uplod-video', uploadController.uploadvideo);


module.exports = router;
