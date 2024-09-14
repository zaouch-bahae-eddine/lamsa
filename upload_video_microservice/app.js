var express = require('express');
var app = express();
const uploadRoutes = require('./src/routes/upload');

app.use(express.json());

app.use('/upload', uploadRoutes);

app.get('/', function (req, res) {
  res.send('welcome to upload microservice');
});

app.listen(3001, function () {
  console.log('Server ready: localhost:3001');
});