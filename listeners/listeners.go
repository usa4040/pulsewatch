package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(OnIncidentOpened),
	laravel.Listen(OnIncidentResolved),
}
