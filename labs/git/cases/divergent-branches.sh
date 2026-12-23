entry=git/divergent-branches

cause() {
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
}

try() {
  git pull
  git log --oneline
}

fix() {
  # The other way must work too. Try it in a copy.
  cp -r . ../copy
  git -C ../copy pull --no-rebase
  git pull --rebase
}
