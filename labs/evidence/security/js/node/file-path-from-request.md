# A visitor may be able to choose which file Node.js opens

Tested on 2026-12-24 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
echo 'SECRET_KEY=only-for-the-server' >.env
mkdir -p files && echo 'Shoes: 50' >files/prices.txt
write server.js <<'E'
import path from 'node:path';
import express from 'express';

const app = express();
app.get('/download', (req, res) => {
  const file = path.resolve('files', req.query.name);
  res.sendFile(file, { dotfiles: 'allow' });
});
app.listen(process.env.PORT);
E
````

## 2. Attack it
````sh
serve node server.js
# Leave the folder "files".
page '/download?name=../.env' | shows only-for-the-server
````

The attack works:
````text
SECRET_KEY=only-for-the-server
````

## 3. What Oopsdex finds
````text
server.js:6
  const file = path.resolve('files', req.query.name);
````

## 4. The safe code
````sh
sed -i '/const file/d' server.js
sed -i "s/res.sendFile(.*/res.sendFile(req.query.name, { root: path.resolve('files'), dotfiles: 'allow' });/" server.js
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Error</title>
</head>
<body>
<pre>ForbiddenError: Forbidden<br> &nbsp; &nbsp;at createHttpError (/app/node_modules/send/index.js:861:12)<br> &nbsp; &nbsp;at SendStream.error (/app/node_modules/send/index.js:168:31)<br> &nbsp; &nbsp;at SendStream.pip
</body>
</html>
````
