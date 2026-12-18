<!--
SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)

SPDX-License-Identifier: Apache-2.0
-->

# Changelog

All notable changes in this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.5.0] - 2026-02-20

### Added

- **Insecure Option:** Added the `WithInsecure` option to configure the OTLP exporter for insecure connections.
- **Automatic Protocol Stripping:** Added automatic protocol stripping from the endpoint. The SDK now determines whether to use `http` or `https` based on the `WithInsecure` option.

## [0.4.5] - 2026-02-16

### Removed

- **HTTPS/HTTP Endpoint Detection:** Removed automatic protocol stripping from endpoints. The SDK now uses the protocol exactly as provided in the configuration. Previously, the protocol was being stripped regardless of whether it was HTTP or HTTPS, which caused issues since `WithInsecure` automatically adds "http://" prefix. 

## [0.4.4] - 2026-02-16

### Added

- **HTTPS/HTTP Endpoint Detection:** Automatic protocol detection based on endpoint configuration. Endpoints are parsed to detect HTTPS or HTTP, and the exporter is configured accordingly with proper TLS settings.

## [0.4.3] - 2026-02-02

### Added

- **Kubernetes Support:** Automated namespace, pod name, and node name retrieval for label attributes.
  - *Note:* Labels are retrieved from environment variables first, falling back to ServiceAccount files and Host metadata.

### Changed

- **Label Formatting:** Labels are now flattened into top-level keys instead of a nested JSON object to improve queryability in backends (e.g., Prometheus/Grafana/SigNoz).
  - **Old:** `{"labels": {"field1": "value1"}}`
  - **New:** `{"labels.field1": "value1"}`

### Fixed

- **Metrics Cardinality:** Removed dynamic UUIDs from counters and histograms. This prevents "high cardinality" issues where every increment was incorrectly treated as a new unique metric series.
