---
title: .NET code uses an object that is null
match: 'System\.NullReferenceException'
example: 'Unhandled exception. System.NullReferenceException: Object reference not set to an instance of an object.'
links:
  - https://learn.microsoft.com/en-us/dotnet/api/system.nullreferenceexception
  - https://learn.microsoft.com/en-us/dotnet/csharp/fundamentals/null-safety/nullable-reference-types
---

## Cause
The code uses a property or a method of an object, but there is no object: the variable
is `null`. Often a search found nothing, like `FirstOrDefault()`, or a property never got
a value.

## Fix
1. Find the line. The first `at` line with your own code shows the file and the line.
   In `user.Address.City`, both `user` and `Address` can be null.
2. Find out why it is null, and give it a value there. This is the real fix.
3. If null is normal here, say what should happen then:
   `var city = user?.Address?.City ?? "unknown";`
4. If a parameter must never be null, stop early with a clear message:
   `ArgumentNullException.ThrowIfNull(user);`
5. Let the compiler find more of these. Put this in the `.csproj` file (new projects have
   it already), and read the warnings, like CS8602:
   `<Nullable>enable</Nullable>`

Don't write `user!.Name` to get past this. The `!` only hides the warning. The app still
stops with the same error.
