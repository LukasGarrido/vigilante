package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(FollowIncident),
	laravel.Listen(ReportRecovery),
	laravel.Listen(StopFollowing),
}
