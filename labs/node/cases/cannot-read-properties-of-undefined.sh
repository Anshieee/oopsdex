entry=js/cannot-read-properties-of-undefined

cause() {
  write server.js <<'E'
  import express from 'express';

  const users = [{ id: 1, name: 'Ana' }];
  const app = express();
  app.get('/users/:id', (req, res) => {
    const user = users.find((user) => user.id === Number(req.params.id));
    res.send(`Hello ${user.name}`);
  });
  app.listen(process.env.PORT);
E
}

try() {
  serve node server.js
  # This user doesn't exist.
  page /users/2 --fail || { cat server.log; return 1; }
}

fix() {
  sed -i "s/^  res.send/  if (!user) return res.send('User not found');\n&/" server.js
}
