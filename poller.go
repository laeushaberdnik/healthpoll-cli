package main

import (
	"context"
	"io"
	"net/http"
	"time"
)

type Result struct {
	Name       string
	URL        string
	StatusCode int
	Latency    time.Duration
	Err        error
}

func (r Result) Healthy() bool {
	return r.Err == nil && r.StatusCode >= 200 && r.StatusCode < 300
}

type Poller struct {
	client *http.Client
	now    func() time.Time
}

func NewPoller(client *http.Client) *Poller {
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	return &Poller{client: client, now: time.Now}
}

func (p *Poller) PollAll(ctx context.Context, cfg Config) []Result {
	results := make([]Result, 0, len(cfg.Endpoints))
	for _, ep := range cfg.Endpoints {
		results = append(results, p.pollOne(ctx, ep))
	}
	return results
}

func (p *Poller) pollOne(ctx context.Context, ep Endpoint) Result {
	res := Result{Name: ep.Name, URL: ep.URL}
	if ep.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, ep.Timeout)
		defer cancel()
	}
	start := p.now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep.URL, nil)
	if err != nil {
		res.Err = err
		res.Latency = p.now().Sub(start)
		return res
	}
	resp, err := p.client.Do(req)
	res.Latency = p.now().Sub(start)
	if err != nil {
		res.Err = err
		return res
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 2048))
	res.StatusCode = resp.StatusCode
	return res
}
