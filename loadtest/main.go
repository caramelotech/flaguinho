package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/caramelotech/flaguinho/sdk/featureflag"
)

const (
	serverURL    = "http://localhost:3000"
	project      = "loadtest"
	serviceToken = "service"
	sdkToken     = "sdk"

	steadyFlag  = "steady"
	toggledFlag = "toggled"
	missingFlag = "missing"

	duration         = 30 * time.Second
	workers          = 50
	workerPause      = 10 * time.Millisecond
	cyclesPerBatch   = 100
	readsPerCycle    = 3
	toggleInterval   = 2 * time.Second
	refreshInterval  = 250 * time.Millisecond
	propagationLimit = time.Second
	progressInterval = 3 * time.Second
	requestTimeout   = 10 * time.Second
)

type stats struct {
	reads, errors, checked, stale, toggles atomic.Int64
	readingTime                            atomic.Int64
}

func (s *stats) String() string {
	averageRead := time.Duration(s.readingTime.Load() / max(s.reads.Load(), 1))
	return fmt.Sprintf("leituras: %d | média: %s | erros: %d | alternâncias: %d | valores conferidos: %d | desatualizados: %d",
		s.reads.Load(), averageRead, s.errors.Load(), s.toggles.Load(), s.checked.Load(), s.stale.Load())
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("❌ %v", err)
	}
	log.Print("✅ Teste de carga concluído")
}

func run() error {
	for _, flag := range []string{steadyFlag, toggledFlag} {
		if err := saveFlag(flag, true); err != nil {
			return fmt.Errorf("criar flag %s: %w", flag, err)
		}
	}

	sdk := featureflag.NewFeatureFlagSDK(serverURL, project).WithToken(sdkToken).WithEventualConsistency(refreshInterval)
	sdkContext, stopSDK := context.WithCancel(context.Background())
	defer stopSDK()
	go sdk.Listen(sdkContext)
	if err := waitUntilLoaded(sdk); err != nil {
		return err
	}

	log.Printf("⚡ %d workers por %s, alternando uma flag a cada %s", workers, duration, toggleInterval)
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	var results stats
	var published publishedValue
	published.publish(true, time.Now().Add(propagationLimit))

	var running sync.WaitGroup
	running.Go(func() { toggle(ctx, &results, &published) })
	running.Go(func() { every(ctx, progressInterval, func() { log.Print(&results) }) })
	for range workers {
		running.Go(func() {
			every(ctx, workerPause, func() { readBatch(sdk, &results, &published) })
		})
	}
	running.Wait()

	log.Printf("📊 %s", &results)
	if results.errors.Load() > 0 || results.stale.Load() > 0 {
		return fmt.Errorf("%d erros e %d valores desatualizados há mais de %s", results.errors.Load(), results.stale.Load(), propagationLimit)
	}
	return nil
}

func waitUntilLoaded(sdk *featureflag.FeatureFlagSDK) error {
	for deadline := time.Now().Add(requestTimeout); time.Now().Before(deadline); time.Sleep(workerPause) {
		if sdk.GetFeatureFlag(steadyFlag).Val() {
			return nil
		}
	}
	return fmt.Errorf("o SDK não carregou as flags em %s", requestTimeout)
}

func toggle(ctx context.Context, results *stats, published *publishedValue) {
	active := true
	every(ctx, toggleInterval, func() {
		active = !active
		published.startChange()
		if err := saveFlag(toggledFlag, active); err != nil {
			results.errors.Add(1)
			log.Printf("⚠️ alternar flag: %v", err)
			return
		}
		published.publish(active, time.Now().Add(propagationLimit))
		results.toggles.Add(1)
	})
}

func readBatch(sdk *featureflag.FeatureFlagSDK, results *stats, published *publishedValue) {
	expected := published.current()
	var errors, stale int64

	start := time.Now()
	settled := expected.settledAt(start)
	for range cyclesPerBatch {
		if !sdk.GetFeatureFlag(missingFlag).WithDefault(true) {
			errors++
		}
		if active, err := sdk.GetFeatureFlag(steadyFlag).Err(); err != nil || !active {
			errors++
		}
		active, err := sdk.GetFeatureFlag(toggledFlag).Err()
		if err != nil {
			errors++
		} else if settled && active != expected.active {
			stale++
		}
	}
	results.readingTime.Add(int64(time.Since(start)))
	results.reads.Add(cyclesPerBatch * readsPerCycle)
	results.errors.Add(errors)

	changedWhileReading := published.current() != expected
	if settled && !changedWhileReading {
		results.checked.Add(cyclesPerBatch)
		results.stale.Add(stale)
	}
}

func every(ctx context.Context, interval time.Duration, action func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			action()
		}
	}
}

func saveFlag(name string, active bool) error {
	client := &http.Client{Timeout: requestTimeout}

	getRequest, err := http.NewRequest(http.MethodGet, serverURL+"/featureflag/"+project+"/"+name, nil)
	if err != nil {
		return err
	}
	getRequest.Header.Set("Authorization", serviceToken)
	getResponse, err := client.Do(getRequest)
	if err != nil {
		return err
	}
	defer getResponse.Body.Close()

	var current struct {
		ID      string `json:"id"`
		Version int    `json:"version"`
	}
	switch getResponse.StatusCode {
	case http.StatusOK:
		if err := json.NewDecoder(getResponse.Body).Decode(&current); err != nil {
			return err
		}
	case http.StatusNotFound:
	default:
		return fmt.Errorf("status %s", getResponse.Status)
	}

	payload := map[string]any{"flag_name": name, "description": "teste de carga", "active": active}
	if current.Version > 0 {
		payload["id"] = current.ID
		payload["version"] = current.Version
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodPatch, serverURL+"/featureflag/"+project, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", serviceToken)

	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("status %s", response.Status)
	}
	return nil
}
