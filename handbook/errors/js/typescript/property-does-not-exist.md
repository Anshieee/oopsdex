---
title: TypeScript doesn't know this field on the type
match: 'Property ''[^'']+'' does not exist on type'
example:
  - 'error TS2339: Property ''age'' does not exist on type ''{ name: string; }''.'
  - 'error TS2551: Property ''nme'' does not exist on type ''User''. Did you mean ''name''?'
links:
  - https://www.typescriptlang.org/docs/handbook/2/narrowing.html
  - https://www.typescriptlang.org/docs/handbook/2/objects.html
---

## Cause
The code reads a field that isn't in the type. The name has a typo, the type is older than
the data, or the value can be one of several types and only some of them have the field.

## Fix
1. Check the spelling. TypeScript often says "Did you mean" with the right name.
2. If the data really has this field, add it to the type. Put `?` if it can be missing:
   ```ts
   interface User { name: string; age?: number }
   ```
3. If the value can be one of several types, check which one it is first:
   ```ts
   if ("radius" in shape) console.log(shape.radius);
   ```
4. If the type has "Promise" in it, wait for the value: `const user = await loadUser()`

Don't write `(user as any).age`. The error goes away, but TypeScript stops checking this
value. A typo is then only found when the app runs, and the field is `undefined`.
