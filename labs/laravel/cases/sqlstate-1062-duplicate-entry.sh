entry=php/laravel/sqlstate-1062-duplicate-entry

cause() {
  start_mysql
  use_mysql right-password
  php artisan migrate --force
  # The seeder of a new project makes a test user. It works only once.
  php artisan db:seed --force
}

try() {
  php artisan db:seed --force --no-ansi
}

fix() {
  write database/seeders/DatabaseSeeder.php <<'E'
  <?php
  namespace Database\Seeders;

  use App\Models\User;
  use Illuminate\Database\Seeder;

  class DatabaseSeeder extends Seeder
  {
      public function run(): void
      {
          User::firstOrCreate(
              ['email' => 'test@example.com'],
              ['name' => 'Test User', 'password' => 'only-for-tests'],
          );
      }
  }
E
}
