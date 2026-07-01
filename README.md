# Cross-Platform Weather Alert App

This project contains a Go backend and an Android Jetpack Compose client skeleton for configurable weather alerts.

The backend evaluates weather observations against user-defined thresholds. The Android client shows how a mobile app would collect preferences and display alert state.

## Project Status

Portfolio prototype. The Go backend, alert evaluator, HTTP API, backend tests, and Android UI skeleton are implemented. Live weather-provider integration and push notifications are documented as next steps.

## What It Demonstrates

- API design for location-based alert preferences
- Threshold evaluation and edge-case handling
- Go backend structure
- Kotlin/Jetpack Compose mobile UI structure
- Clear separation between backend alert logic and client presentation

## Backend

```bash
cd backend-go
go test ./...
go run ./cmd/server
```

The Go commands require Go to be installed locally.

## Android

Open the `android` folder in Android Studio. The included Kotlin files are a project skeleton for the preference and alert UI.

## Resume-Safe Description

Built a cross-platform weather alert prototype with a Go backend for threshold evaluation and an Android Jetpack Compose client skeleton for location preferences and alert display.

Avoid saying this has push notifications or production delivery guarantees until Firebase/FCM or another notification service is actually wired up.
