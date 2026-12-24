---
title: A React hook is called in the wrong place
match:
  - 'Invalid hook call\. Hooks can only be called inside'
  - 'Minified React error #321'
example:
  - 'Error: Invalid hook call. Hooks can only be called inside of the body of a function component.'
  - 'Error: Minified React error #321; visit https://react.dev/errors/321 for the full message'
links:
  - https://react.dev/warnings/invalid-hook-call-warning
  - https://react.dev/reference/rules/rules-of-hooks
---

## Cause
Hooks like `useState` work only while React renders a component. Here, one is called
somewhere else, or the project has two copies of React that don't know each other. Newer
versions then also say `Cannot read properties of null (reading 'useState')`.

## Fix
1. Call the hook at the top of a component or of your own hook. Not in a click handler, in
   a class, inside `useEffect` or outside of the component:
   ```jsx
   function Counter() {
     const [count, setCount] = useState(0);
     return <button onClick={() => setCount(count + 1)}>{count}</button>;
   }
   ```
2. Write `<Counter />` and never `Counter()`. Only then, it's a component for React.
3. If the code looks right, look for a second copy of React: `npm ls react`
   All lines must show the same version. If a package brings its own, update that package.
   A package of yours needs `react` in `peerDependencies`, and not in `dependencies`.
4. `react` and `react-dom` must have the same version:
   `npm install react@latest react-dom@latest`
