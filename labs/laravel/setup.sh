# The newest Laravel, exactly as a new project gets it, with an SQLite database.
export COMPOSER_ALLOW_SUPERUSER=1 COMPOSER_NO_INTERACTION=1

setup() {
  composer create-project laravel/laravel .
  touch database/database.sqlite
  php artisan migrate --force
}

versions() {
  php artisan --version --no-ansi | sed 's/ Framework//'
  php -r 'echo "PHP ", PHP_VERSION, "\n";'
}

# visit <path> opens a page. If it fails, it prints the error from the log.
visit() {
  rm -f storage/logs/laravel.log
  start_laravel
  local code
  code=$(page "$1" -o page.html -w '%{http_code}')
  echo "GET $1: HTTP $code"
  if [ "$code" -ge 400 ]; then
    head -5 storage/logs/laravel.log
    return 1
  fi
}

start_laravel() {
  serve env -C public php -S "127.0.0.1:$PORT" ../vendor/laravel/framework/src/Illuminate/Foundation/resources/server.php
}

# start_mysql starts an empty MySQL or MariaDB server on port $((PORT + 1)), with
# the user "shop" and the password "right-password". It runs until the case ends.
start_mysql() {
  local dir=$APP/../mysql port=$((PORT + 1)) server
  mkdir -p "$dir/data"
  # A copy, because Ubuntu's AppArmor only lets the original use /var/lib/mysql.
  cp "$(command -v mariadbd || PATH=$PATH:/usr/sbin command -v mysqld)" "$dir/server"; server=$dir/server
  if command -v mariadb-install-db >/dev/null; then
    mariadb-install-db --no-defaults --user="$(id -un)" --datadir="$dir/data" --auth-root-authentication-method=normal >/dev/null
  else
    "$server" --no-defaults --initialize-insecure --user="$(id -un)" --datadir="$dir/data"
  fi
  "$server" --no-defaults --user="$(id -un)" --datadir="$dir/data" --socket="/tmp/oopsdex-$port.sock" \
    --port="$port" --bind-address=127.0.0.1 --pid-file="$dir/../mysql.pid" >"$dir/log" 2>&1 &
  local sql="CREATE DATABASE shop; CREATE USER 'shop'@'%' IDENTIFIED BY 'right-password'; GRANT ALL ON shop.* TO 'shop'@'%';
    CREATE USER 'shop'@'localhost' IDENTIFIED BY 'right-password'; GRANT ALL ON shop.* TO 'shop'@'localhost';"
  for _ in $(seq 100); do
    if mysql --no-defaults -u root --socket="/tmp/oopsdex-$port.sock" -e "$sql" 2>/dev/null; then return; fi
    sleep 0.2
  done
  cat "$dir/log"; return 1
}

# use_mysql <password> writes the MySQL settings to .env.
use_mysql() {
  sed -i '/^#* *DB_/d; s/^SESSION_DRIVER=.*/SESSION_DRIVER=file/; s/^CACHE_STORE=.*/CACHE_STORE=file/' .env
  cat >>.env <<ENV
DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=$((PORT + 1))
DB_DATABASE=shop
DB_USERNAME=shop
DB_PASSWORD=$1
ENV
}
