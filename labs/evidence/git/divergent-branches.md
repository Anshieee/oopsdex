# Git doesn't know how to combine your commits with the new ones

Tested on 2026-12-23 with Git 2.43.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
git clone --bare . ../server.git
git remote add origin ../server.git
git fetch origin
git branch --set-upstream-to=origin/main
# Somebody else pushes a commit.
git clone ../server.git ../colleague
echo 'Shoes: 50' > ../colleague/prices.txt
git -C ../colleague add .
git -C ../colleague commit -m 'Add the prices'
git -C ../colleague push
# We have a commit too.
echo 'Welcome to the shop' > page.txt
git commit -am 'Change the page'
````

## 2. Run the app
````sh
git pull
git log --oneline
````

It fails with the real error:
````text
From ../server
   5846c8a..a46f123  main       -> origin/main
hint: You have divergent branches and need to specify how to reconcile them.
hint: You can do so by running one of the following commands sometime before
hint: your next pull:
hint: 
hint:   git config pull.rebase false  # merge
hint:   git config pull.rebase true   # rebase
hint:   git config pull.ff only       # fast-forward only
hint: 
hint: You can replace "git config" with "git config --global" to set a default
hint: preference for all repositories. You can also pass --rebase, --no-rebase,
hint: or --ff-only on the command line to override the configured default per
hint: invocation.
fatal: Need to specify how to reconcile divergent branches.
````

## 3. What Oopsdex says
````text
❌ Git doesn't know how to combine your commits with the new ones
   Need to specify how to reconcile divergent branches.
````

## 4. Apply the fix
````sh
# The other way must work too. Try it in a copy.
cp -r . ../copy
git -C ../copy pull --no-rebase
git pull --rebase
````

## 5. Run it again
The error is gone:
````text
Already up to date.
9f989f4 Change the page
a46f123 Add the prices
5846c8a Add the page
````
