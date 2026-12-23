# Text is run as JavaScript code

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
echo 'SECRET_KEY=only-for-the-server' >.env
write server.js <<'E'
import express from 'express';

const app = express();
app.get('/total', (req, res) => {
  const total = eval(req.query.formula);
  res.send(`Total: ${total}`);
});
app.listen(process.env.PORT);
E
````

## 2. Attack it
````sh
serve node --env-file=.env server.js
page '/total?formula=process.env.SECRET_KEY' | shows only-for-the-server
````

The attack works:
````text
Total: only-for-the-server
````

## 3. What Oopsdex finds
````text
server.js:5
  const total = eval(req.query.formula);
````

## 4. The safe code
````sh
# A math library that doesn't run code.
npm install mathjs
sed -i "1i import { evaluate } from 'mathjs';" server.js
sed -i 's/eval(req/evaluate(req/' server.js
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
<pre>Error: Undefined symbol process<br> &nbsp; &nbsp;at SymbolNode.onUndefinedSymbol (file:///app/node_modules/mathjs/lib/esm/expression/node/SymbolNode.js:99:13)<br> &nbsp; &nbsp;at file:///app/node_modules/mathjs/lib/
</body>
</html>
````
