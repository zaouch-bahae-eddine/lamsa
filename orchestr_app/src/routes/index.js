const express = require('express');
const setupVideoRoutes = require('./videos');

async function setupRoutes() {
    const router = express.Router();
    const videoRoutes = await setupVideoRoutes();
    router.use('/videos', videoRoutes);
    return router;
}

module.exports = setupRoutes;