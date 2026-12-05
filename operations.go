// Code generated from the OhSpotted OpenAPI document. DO NOT EDIT.

package ohspotted

import "context"

// AddTarget — Follow a page. Adds a LinkedIn profile, company page or job to the list. The first read happens shortly after, usually within minutes, and only takes the starting picture: signals are what changes after it, once a day. Needs the credits of one read (2 fo…
//
// POST /targets
func (c *Client) AddTarget(ctx context.Context, params *AddTargetParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["add_target"], params.params(), options)
}

// GetTarget — Get a page you follow. One target, with its latest signal.
//
// GET /targets/{id}
func (c *Client) GetTarget(ctx context.Context, params *GetTargetParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_target"], params.params(), options)
}

// GetUsage — Get your plan and credits. The plan, the credits left, how many pages are followed and how many the plan allows, and the credits the active pages use in 30 days. Everything here uses the account's own list and credits, like the app: each page followed is read once a…
//
// GET /usage
func (c *Client) GetUsage(ctx context.Context, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_usage"], nil, options)
}

// ListSignals — Read what changed on all your pages. The signals found on every page of the list since each was added, newest first: the same as The Tea in the app.
//
// GET /signals
func (c *Client) ListSignals(ctx context.Context, params *ListSignalsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_signals"], params.params(), options)
}

// ListTargetSignals — Read what changed on a page. The signals found on one page since the account added it, newest first. A signal is a change between two daily reads: nothing is found between them, and a change made and undone between two reads is never seen.
//
// GET /targets/{id}/signals
func (c *Client) ListTargetSignals(ctx context.Context, params *ListTargetSignalsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_target_signals"], params.params(), options)
}

// ListTargets — List the pages you follow. The account's list, newest first, with each page's state and its latest signal. A target is a LinkedIn profile, company page or job followed by the account. Send url to find out whether one LinkedIn page is on the list.
//
// GET /targets
func (c *Client) ListTargets(ctx context.Context, params *ListTargetsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_targets"], params.params(), options)
}

// MarkSignalsSeen — Mark everything as seen. Marks every signal found so far as seen, on every page of the list. No body is needed. For one page, send seen: true to PATCH /targets/{id}.
//
// POST /signals/seen
func (c *Client) MarkSignalsSeen(ctx context.Context, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mark_signals_seen"], nil, options)
}

// RemoveTarget — Stop following a page. Takes the page off the list. Its signals are no longer shown to the account; nothing else changes for the people who follow it too.
//
// DELETE /targets/{id}
func (c *Client) RemoveTarget(ctx context.Context, params *RemoveTargetParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["remove_target"], params.params(), options)
}

// UpdateTarget — Pause, resume, mute or mark a page as seen. Send paused, muted and/or seen. A paused page isn't read and costs nothing; a muted page is still read and its signals are kept, but it isn't in the daily email. seen: true marks every signal found on the page so far as seen. A page paused…
//
// PATCH /targets/{id}
func (c *Client) UpdateTarget(ctx context.Context, params *UpdateTargetParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["update_target"], params.params(), options)
}

// endpoints lists every documented operation by its snake_case name.
var endpoints = map[string]endpoint{
	"add_target":          {path: "/targets", methods: []string{"POST"}, json: true, required: []string{"url"}},
	"get_target":          {path: "/targets/{id}", methods: []string{"GET"}, json: true, required: []string{"id"}},
	"get_usage":           {path: "/usage", methods: []string{"GET"}, json: true, required: []string{}},
	"list_signals":        {path: "/signals", methods: []string{"GET"}, json: true, required: []string{}},
	"list_target_signals": {path: "/targets/{id}/signals", methods: []string{"GET"}, json: true, required: []string{"id"}},
	"list_targets":        {path: "/targets", methods: []string{"GET"}, json: true, required: []string{}},
	"mark_signals_seen":   {path: "/signals/seen", methods: []string{"POST"}, json: true, required: []string{}},
	"remove_target":       {path: "/targets/{id}", methods: []string{"DELETE"}, json: true, required: []string{"id"}},
	"update_target":       {path: "/targets/{id}", methods: []string{"PATCH"}, json: true, required: []string{"id"}},
}
