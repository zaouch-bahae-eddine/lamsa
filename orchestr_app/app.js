var express = require('express');
var app = express();
const publisher = require('./src/services/rabbitmq/publisher');


app.get('/', function (req, res) {
  res.send('Hello Worldd!');
  publisher.publishMessage('video_queue', 'Hello from Chef orchester!');
});

app.listen(3000, function () {
  console.log('Server ready: localhost:3000');
});