entry=php/laravel/storage-not-writable

cause() {
  # Now another user owns the folder, like after running a command with sudo.
  as_admin chown -R nobody storage/logs
  as_admin chmod -R go-w storage/logs
}

try() {
  as_normal_user php artisan tinker --execute='Log::info("Order 1 was paid"); echo "The log works";'
}

fix() {
  as_admin chown -R "$(id -un)" storage/logs
}

# root may write everywhere. Without its special rights, it is like other users.
as_normal_user() {
  if [ "$(id -u)" = 0 ]; then setpriv --bounding-set=-all "$@"; else "$@"; fi
}
