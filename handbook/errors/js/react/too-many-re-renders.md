---
title: A React component changes its state on every render
match:
  - 'Too many re-renders\. React limits the number of renders'
  - 'Minified React error #301'
example:
  - 'Error: Too many re-renders. React limits the number of renders to prevent an infinite loop.'
  - 'Error: Minified React error #301; visit https://react.dev/errors/301 for the full message'
links: https://react.dev/reference/react/useState#im-getting-an-error-too-many-re-renders
---

## Cause
The component sets its state while it renders. React renders it again because of
that, it sets the state again, and so on. Often a click handler is called at once,
instead of being given to the button.

## Fix
1. Give the button a function, don't call it:
   ```jsx
   <button onClick={setCount(count + 1)}>        // wrong: runs on every render
   <button onClick={() => setCount(count + 1)}>  // right: runs on a click
   ```
2. If you can calculate a value from other values, it doesn't need a state:
   ```jsx
   const total = price * amount;
   ```
3. Set the state where something happens: in an event handler, or in `useEffect`
   with a list of what it depends on.
