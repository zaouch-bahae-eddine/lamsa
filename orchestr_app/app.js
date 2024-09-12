var express = require('express');
var app = express();

app.get('/', function (req, res) {
  res.send('Hello Worldd!');
});

app.listen(3000, function () {
  console.log('Server ready: localhost:3000');
});