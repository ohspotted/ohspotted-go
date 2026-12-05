// Code generated from the OhSpotted OpenAPI document. DO NOT EDIT.

package ohspotted

// AddTargetParams holds the parameters of AddTarget (POST /targets).
// Required fields are plain values; optional fields are pointers (use ohspotted.String, ohspotted.Float, ohspotted.Bool) or nil slices and maps.
type AddTargetParams struct {
	// The page's LinkedIn address, as copied from a browser (with or without https and www)
	URL string `json:"url" api:"url,required"`
}

func (p *AddTargetParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 1)
	if p.URL != "" {
		values = append(values, param{"url", p.URL})
	}
	return values
}

// GetTargetParams holds the parameters of GetTarget (GET /targets/{id}).
// Required fields are plain values; optional fields are pointers (use ohspotted.String, ohspotted.Float, ohspotted.Bool) or nil slices and maps.
type GetTargetParams struct {
	// id returned when the page was added
	ID string `json:"id" api:"id,required"`
}

func (p *GetTargetParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 1)
	if p.ID != "" {
		values = append(values, param{"id", p.ID})
	}
	return values
}

// ListSignalsParams holds the parameters of ListSignals (GET /signals).
// Required fields are plain values; optional fields are pointers (use ohspotted.String, ohspotted.Float, ohspotted.Bool) or nil slices and maps.
type ListSignalsParams struct {
	// Signals returned, newest first Default: 50.
	Limit *int64 `json:"limit" api:"limit"`
	// 1 (or true) for the signals not seen yet only; 0 (the default) for all of them Default: 0.
	Unread *int64 `json:"unread" api:"unread"`
}

func (p *ListSignalsParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 2)
	if p.Limit != nil {
		values = append(values, param{"limit", *p.Limit})
	}
	if p.Unread != nil {
		values = append(values, param{"unread", *p.Unread})
	}
	return values
}

// ListTargetSignalsParams holds the parameters of ListTargetSignals (GET /targets/{id}/signals).
// Required fields are plain values; optional fields are pointers (use ohspotted.String, ohspotted.Float, ohspotted.Bool) or nil slices and maps.
type ListTargetSignalsParams struct {
	// id returned when the page was added
	ID string `json:"id" api:"id,required"`
	// Signals returned, newest first Default: 50.
	Limit *int64 `json:"limit" api:"limit"`
	// 1 (or true) for the signals not seen yet only; 0 (the default) for all of them Default: 0.
	Unread *int64 `json:"unread" api:"unread"`
}

func (p *ListTargetSignalsParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 3)
	if p.ID != "" {
		values = append(values, param{"id", p.ID})
	}
	if p.Limit != nil {
		values = append(values, param{"limit", *p.Limit})
	}
	if p.Unread != nil {
		values = append(values, param{"unread", *p.Unread})
	}
	return values
}

// ListTargetsParams holds the parameters of ListTargets (GET /targets).
// Required fields are plain values; optional fields are pointers (use ohspotted.String, ohspotted.Float, ohspotted.Bool) or nil slices and maps.
type ListTargetsParams struct {
	// Only the target that follows this LinkedIn address (with or without https, www or tracking parameters): one item, or none when the page isn't on the list
	URL *string `json:"url" api:"url"`
	// Only this kind of page Allowed values: profile, company, job.
	Kind *string `json:"kind" api:"kind"`
	// Page number Default: 1.
	Page *int64 `json:"page" api:"page"`
	// Targets per page Default: 50.
	Limit *int64 `json:"limit" api:"limit"`
}

func (p *ListTargetsParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 4)
	if p.URL != nil {
		values = append(values, param{"url", *p.URL})
	}
	if p.Kind != nil {
		values = append(values, param{"kind", *p.Kind})
	}
	if p.Page != nil {
		values = append(values, param{"page", *p.Page})
	}
	if p.Limit != nil {
		values = append(values, param{"limit", *p.Limit})
	}
	return values
}

// RemoveTargetParams holds the parameters of RemoveTarget (DELETE /targets/{id}).
// Required fields are plain values; optional fields are pointers (use ohspotted.String, ohspotted.Float, ohspotted.Bool) or nil slices and maps.
type RemoveTargetParams struct {
	// id returned when the page was added
	ID string `json:"id" api:"id,required"`
}

func (p *RemoveTargetParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 1)
	if p.ID != "" {
		values = append(values, param{"id", p.ID})
	}
	return values
}

// UpdateTargetParams holds the parameters of UpdateTarget (PATCH /targets/{id}).
// Required fields are plain values; optional fields are pointers (use ohspotted.String, ohspotted.Float, ohspotted.Bool) or nil slices and maps.
type UpdateTargetParams struct {
	// id returned when the page was added
	ID string `json:"id" api:"id,required"`
	// true to pause, false to resume
	Paused *bool `json:"paused" api:"paused"`
	// true to leave it out of the email
	Muted *bool `json:"muted" api:"muted"`
	// true to mark its signals as seen; false is refused
	Seen *bool `json:"seen" api:"seen"`
}

func (p *UpdateTargetParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 4)
	if p.ID != "" {
		values = append(values, param{"id", p.ID})
	}
	if p.Paused != nil {
		values = append(values, param{"paused", *p.Paused})
	}
	if p.Muted != nil {
		values = append(values, param{"muted", *p.Muted})
	}
	if p.Seen != nil {
		values = append(values, param{"seen", *p.Seen})
	}
	return values
}
