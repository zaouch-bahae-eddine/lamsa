const express = require('express');
const app = express();
const cors = require('cors');
const db = require('./src/services/db/connection');
const setupRoutes = require('./src/routes');

app.use(cors());

const publisher = require('./src/services/rabbitmq/publisher');

setupRoutes().then((routes) => {
  app.use('/api', routes);
  const PORT = process.env.PORT || 3000;
  app.listen(PORT, () => {
    console.log(`Server is running on port ${PORT}`);
  });
});

app.get('/', function (req, res) {
  res.send('Hello Worldd!');
  publisher.publishMessage('video_queue', 'Hello from Chef orchester!');
});


