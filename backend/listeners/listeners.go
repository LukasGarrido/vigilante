package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(AlertSiteDown),
	laravel.Listen(AlertSiteRecovered),
}
