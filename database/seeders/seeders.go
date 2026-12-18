// Package seeders fills a new database with what the site needs: the first admin, then the dictionary they publish.
package seeders

import laravel "go.laravel.com"

// All lists the seeders in the order they run. Each leaves alone a database that has what it adds, so migrate --seed
// can run on every deployment.
var All = []laravel.Seeder{
	{Name: "admin", Run: Admin, WithoutEvents: true},
	{Name: "dictionary", Run: Dictionary},
}
