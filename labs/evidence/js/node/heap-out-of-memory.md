# Node.js ran out of memory

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# A limit that is too low for this build, like on a small server.
echo 'NODE_OPTIONS=--max-old-space-size=20 npm run build' >build.sh
````

## 2. Run the app
````sh
bash build.sh
````

It fails with the real error:
````text
> app@1.0.0 build
> webpack --mode=production
<--- Last few GCs --->
 0[25241:0x2ac34000]      280 ms: Mark-Compact (reduce) 19.8 (21.3) -> 19.0 (21.1) MB, pooled: 0 MB, 11.62 / 0.00 ms  (+ 0.0 ms in 0 steps since start of marking, biggest step 0.0 ms, walltime since start of marking 19 m
<--- JS stacktrace --->
FATAL ERROR: Reached heap limit Allocation failed - JavaScript heap out of memory
----- Native stack trace -----
 1: 0x57e3aac node::OOMErrorHandler(char const*, v8::OOMDetails const&) [webpack]
 2: 0x5a139c8 v8::internal::V8::FatalProcessOutOfMemory(v8::internal::Isolate*, char const*, v8::OOMDetails const&) [webpack]
 3: 0x5b96035  [webpack]
 4: 0x42cbd33 v8::internal::Heap::CollectGarbage(v8::internal::AllocationSpace, v8::internal::GarbageCollectionReason, v8::GCCallbackFlags) [webpack]
 5: 0x42bc8d8 v8::internal::StackGuard::HandleInterrupts(v8::internal::StackGuard::InterruptLevel) [webpack]
 6: 0x42bc545 v8::internal::Runtime_StackGuardWithGap(int, unsigned long*, v8::internal::Isolate*) [webpack]
 7: 0x4d5b6b6  [webpack]
Aborted
````

## 3. What Oopsdex says
````text
❌ Node.js ran out of memory
   JavaScript heap out of memory
````

## 4. Apply the fix
````sh
echo 'NODE_OPTIONS=--max-old-space-size=4096 npm run build' >build.sh
````

## 5. Run it again
The error is gone:
````text
> app@1.0.0 build
> webpack --mode=production
asset main.js 212 KiB [emitted] [minimized] (name: main) 1 related asset
orphan modules 648 KiB [orphan] 8 modules
runtime modules 390 bytes 1 module
./src/index.js + 8 modules 648 KiB [built] [code generated]
webpack 5.114.2 compiled successfully in 2903 ms
````
