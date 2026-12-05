// Package ohspotted is the official Go SDK for the OhSpotted API (https://www.ohspotted.com).
//
// Follow public LinkedIn profiles, company pages and jobs, and read what changed on them as signals, checked once a day.
//
// Create one client and reuse it:
//
//	client, err := ohspotted.NewClient("", nil) // reads OHSPOTTED_API_KEY
//	response, err := client.AddTarget(ctx, ...)
//
// Every documented endpoint has a typed method; Client.Request reaches any other path.
package ohspotted
