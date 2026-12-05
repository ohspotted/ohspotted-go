# OhSpotted Go SDK

The official Go SDK for the [OhSpotted](https://www.ohspotted.com) LinkedIn change tracking API.

Follow public LinkedIn profiles, company pages and jobs, and read what changed on them as signals, checked once a day.

The SDK exposes **9 typed methods**, one per documented endpoint, plus a generic `Request()`. It has no dependencies outside the standard library.

## Requirements

- Go 1.22 or newer

## Installation

```sh
go get github.com/ohspotted/ohspotted-go
```

## Get your API key

[Sign up for OhSpotted](https://www.ohspotted.com/signup) or sign in, then copy your API key from the [dashboard](https://www.ohspotted.com/app). `NewClient("", nil)` reads the `OHSPOTTED_API_KEY` environment variable.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/ohspotted/ohspotted-go"
)

func main() {
	client, err := ohspotted.NewClient("", nil) // reads OHSPOTTED_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	response, err := client.AddTarget(ctx, &ohspotted.AddTargetParams{URL: "https://www.linkedin.com/company/linkedin"})
	if err != nil {
		log.Fatal(err)
	}
	data, err := response.Map()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(data)
}
```

Parameter structs mirror the [API reference](https://www.ohspotted.com/docs). Required fields are plain values; optional fields are pointers — use `ohspotted.String`, `ohspotted.Float`, `ohspotted.Int` and `ohspotted.Bool`.

Decode into your own types with `response.Decode(&value)`.

## HTTP methods

Each method uses the HTTP verb of its endpoint. `GET` and `DELETE` send parameters in the query string; `POST` and `PATCH` send them as a JSON body. Null values are never sent.

## Any endpoint

```go
response, err := client.Request(ctx, "GET", "/account", nil)
```

## Errors

```go
response, err := client.AddTarget(ctx, &ohspotted.AddTargetParams{URL: "https://www.linkedin.com/company/linkedin"})
if apiError, ok := ohspotted.IsAPIError(err); ok {
	log.Printf("HTTP %d %s: %s", apiError.StatusCode, apiError.Code, apiError.Message) // e.g. 402 no_credits
}
```

| Error | When |
| --- | --- |
| `*ConfigurationError` | Missing API key, invalid options or unsupported method. |
| `*SerializationError` | A required parameter is missing or a value can't be sent. |
| `*TransportError` | Network failure, timeout or cancelled context (`errors.Is(err, context.DeadlineExceeded)`). |
| `*APIError` | Non-2xx status (`StatusCode`, `Message`, `Code`, `Response`). `Code` is the API's `error.code`, such as `no_credits`, `target_limit` or `not_found` (empty when absent). |
| `*ResponseDecodingError` | A success response could not be decoded. |

## Retries

Requests are retried up to 3 times after a network error, a `408`, `500`, `502`, `503` or `504`. Other statuses, such as `400`, `401`, `402`, `404` or `429`, and client-side timeouts are not retried: the API's rate limits last until the hour (or the day) is over, and on the free plan every retry would count as a request. The delay starts at 1 second and grows 1.5× per retry (capped at 30 seconds); a `Retry-After` header wins.

```go
client, err := ohspotted.NewClient("", &ohspotted.ClientOptions{
	MaxRetries: 5,                      // negative disables retries
	RetryDelay: 500 * time.Millisecond,
})

// or for one request
response, err := client.AddTarget(ctx, &ohspotted.AddTargetParams{URL: "https://www.linkedin.com/company/linkedin"}, ohspotted.WithMaxRetries(0))
```

## Batch requests

`ohspotted.Batch` runs a function per item with at most 10 calls in flight and returns one `BatchResult` per item, in input order. A failing item never stops the others.

```go
inputs := []string{"https://www.linkedin.com/company/linkedin", "https://www.linkedin.com/company/microsoft", "https://www.linkedin.com/company/github"}
results := ohspotted.Batch(ctx, inputs, 5, func(ctx context.Context, value string) (*ohspotted.Response, error) {
	return client.AddTarget(ctx, &ohspotted.AddTargetParams{URL: value})
})
for _, result := range results {
	if result.Err != nil {
		log.Printf("%s: %v", inputs[result.Index], result.Err)
		continue
	}
	fmt.Println(string(result.Value.Body))
}
```

| Constant | Default | Description |
| --- | --- | --- |
| `DefaultConcurrency` | `10` | Tasks run at the same time by batch |
| `DefaultTimeout` | `120 * time.Second` | Request timeout |
| `MaxRetries` | `3` | Retry attempts after a network error, a 408/5xx |
| `RetryBackoffFactor` | `1.5` | Exponential backoff multiplier |
| `DefaultRetryDelay` | `time.Second` | Delay before the first retry |

## Timeouts and custom HTTP clients

```go
client, err := ohspotted.NewClient("", &ohspotted.ClientOptions{
	Timeout:    60 * time.Second, // default 120 s; negative disables
	HTTPClient: &http.Client{Transport: myTransport},
})
```

Every method also honours the deadline and cancellation of the `context.Context` you pass.

## Endpoints

9 methods, generated from the [OpenAPI document](https://www.ohspotted.com/openapi.json).

| Method | HTTP | Description |
| --- | --- | --- |
| `AddTarget` | POST `/targets` | Adds a LinkedIn profile, company page or job to the list. The first read happens shortly after, usually within minutes, and only takes the… |
| `GetTarget` | GET `/targets/{id}` | One target, with its latest signal. |
| `GetUsage` | GET `/usage` | The plan, the credits left, how many pages are followed and how many the plan allows, and the credits the active pages use in 30 days. Ever… |
| `ListSignals` | GET `/signals` | The signals found on every page of the list since each was added, newest first: the same as The Tea in the app. |
| `ListTargetSignals` | GET `/targets/{id}/signals` | The signals found on one page since the account added it, newest first. A signal is a change between two daily reads: nothing is found betw… |
| `ListTargets` | GET `/targets` | The account's list, newest first, with each page's state and its latest signal. A target is a LinkedIn profile, company page or job followe… |
| `MarkSignalsSeen` | POST `/signals/seen` | Marks every signal found so far as seen, on every page of the list. No body is needed. For one page, send seen: true to PATCH /targets/{id}. |
| `RemoveTarget` | DELETE `/targets/{id}` | Takes the page off the list. Its signals are no longer shown to the account; nothing else changes for the people who follow it too. |
| `UpdateTarget` | PATCH `/targets/{id}` | Send paused, muted and/or seen. A paused page isn't read and costs nothing; a muted page is still read and its signals are kept, but it isn… |

## All OhSpotted SDKs

| SDK | Package | Install |
| --- | --- | --- |
| Node.js | [`@ohspotted/sdk`](https://www.npmjs.com/package/@ohspotted/sdk) | `npm install @ohspotted/sdk` |
| Python | [`ohspotted`](https://pypi.org/project/ohspotted/) | `pip install ohspotted` |
| Go | [`ohspotted-go`](https://pkg.go.dev/github.com/ohspotted/ohspotted-go) | `go get github.com/ohspotted/ohspotted-go` |
| .NET | [`OhSpotted`](https://www.nuget.org/packages/OhSpotted) | `dotnet add package OhSpotted` |
| Ruby | [`ohspotted`](https://rubygems.org/gems/ohspotted) | `gem install ohspotted` |
| PHP | [`ohspotted/sdk`](https://packagist.org/packages/ohspotted/sdk) | `composer require ohspotted/sdk` |
| Java | [`ohspotted-java`](https://github.com/ohspotted/ohspotted-java) | build from source, see its README |
| CLI | [`@ohspotted/cli`](https://www.npmjs.com/package/@ohspotted/cli) | `npm install -g @ohspotted/cli` |
| MCP server | [`@ohspotted/mcp`](https://www.npmjs.com/package/@ohspotted/mcp) | `npx -y @ohspotted/mcp` |

## Trademarks

LinkedIn® is a registered trademark of LinkedIn Corporation. OhSpotted is not affiliated with, endorsed or sponsored by LinkedIn.

## License

MIT — see [LICENSE](LICENSE).
