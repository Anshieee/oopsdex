---
title: A visitor may be able to change a MongoDB filter (NoSQL injection)
files:
  - '*.js'
  - '*.jsx'
  - '*.ts'
  - '*.tsx'
  - '*.mjs'
  - '*.cjs'
match:
  - '\.(find|findOne|findOneAndUpdate|findOneAndDelete|updateOne|updateMany|deleteOne|deleteMany|exists|countDocuments)\(\s*\{[^}]*:\s*req\.(body|query)\b'
  - '\.(find|findOne|findOneAndUpdate|findOneAndDelete|updateOne|updateMany|deleteOne|deleteMany|exists|countDocuments)\(\s*req\.(body|query)\s*[,)]'
except: '\$eq|where:|[sS]ervice\.'
unsafe:
  - 'const user = await User.findOne({ email: req.body.email, password: req.body.password });'
  - 'const posts = await db.collection("posts").find(req.query).toArray();'
safe:
  - 'const user = await User.findOne({ email: String(req.body.email) });'
  - 'const user = await User.findOne({ email: { $eq: req.body.email } });'
  - 'const user = await User.findOne({ where: { email: req.body.email } });'
  - 'await service.deleteMany(req.body);'
  - 'await User.updateOne({ _id: user.id }, { name: req.body.name });'
links:
  - https://mongoosejs.com/docs/api/mongoose.html#Mongoose.prototype.set()
  - https://www.mongodb.com/docs/manual/reference/operator/query/eq/
---

## Risk
A visitor can send an object instead of text, like `{ "password": { "$ne": "" } }`. For
MongoDB, that means "any password that isn't empty", so they log in without knowing it.

## Fix
1. Turn the value into text: `User.findOne({ email: String(req.body.email) })`
2. Never compare passwords in the filter. Find the user by email, and then check the
   password with `bcrypt.compare`.
3. In Mongoose, you can also switch this on for all filters, in addition:
   `mongoose.set("sanitizeFilter", true);`
