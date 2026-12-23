# JavaScript got an HTML page and not JSON

Tested on 2026-12-23 with Node.js 26.15.0, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write server.js <<'E'
import express from 'express';

const app = express();
app.get('/api/prices', (req, res) => res.json({ shoes: 50 }));
app.listen(process.env.PORT);
E
write prices.js <<'E'
// The address is wrong, so Express answers with an error page in HTML.
const response = await fetch(`http://127.0.0.1:${process.env.PORT}/prices`);
console.log(await response.json());
E
````

## 2. Run the app
````sh
serve node server.js
node prices.js
````

It fails with the real error:
````text
<anonymous_script>:1
<!DOCTYPE html>
^
SyntaxError: Unexpected token '<', "<!DOCTYPE "... is not valid JSON
    at JSON.parse (<anonymous>)
    at parseJSONFromBytes (node:internal/deps/undici/undici:2985:19)
    at successSteps (node:internal/deps/undici/undici:7294:27)
    at readAllBytes (node:internal/deps/undici/undici:4441:13)
    at process.processTicksAndRejections (node:internal/process/task_queues:104:5)
Node.js v26.15.0
````

## 3. What Oopsdex says
````text
❌ JavaScript got an HTML page and not JSON
   Unexpected token '<', "<!DOCTYPE "... is not valid JSON
````

## 4. Apply the fix
````sh
sed -i 's|/prices`|/api/prices`|' prices.js
````

## 5. Run it again
The error is gone:
````text
{ shoes: 50 }
````
