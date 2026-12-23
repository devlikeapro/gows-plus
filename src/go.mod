module github.com/devlikeapro/gows

go 1.26.0

toolchain go1.26.10

require (
	github.com/Masterminds/squirrel v1.5.4
	github.com/avast/retry-go v3.0.0+incompatible
	github.com/devlikeapro/goscraper v0.0.0-20260224081950-3e513f796e42 // branch: fork-master
	github.com/golang-migrate/migrate/v4 v4.20.1
	github.com/google/uuid v1.6.0
	github.com/grpc-ecosystem/go-grpc-middleware/v2 v2.3.4
	github.com/h2non/bimg v1.1.9
	github.com/jackc/pgx/v5 v5.11.0
	github.com/jmoiron/sqlx v1.4.0
	github.com/mattn/go-sqlite3 v1.14.55
	github.com/stretchr/testify v1.12.1
	github.com/u2takey/ffmpeg-go v0.5.0
	go.mau.fi/whatsmeow v0.0.0-20260721154117-8b4a8ba0d318 // find "replace" for the project below with a fork project
	google.golang.org/grpc v1.85.0
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/caarlos0/env/v11 v11.4.1
	github.com/go-co-op/gocron/v2 v2.23.2
	github.com/gogo/protobuf v1.3.2
	github.com/jellydator/ttlcache/v3 v3.4.1
	github.com/samber/lo v1.53.0
	go.mau.fi/util v0.12.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/aws/aws-sdk-go v1.55.8 // indirect
	github.com/beeper/argo-go v1.1.2 // indirect
	github.com/coder/websocket v1.8.16 // indirect
	github.com/elliotchance/orderedmap/v3 v3.1.1 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jmespath/go-jmespath v0.4.0 // indirect
	github.com/jonboulle/clockwork v0.5.0 // indirect
	github.com/lann/builder v0.0.0-20180802200727-47ae307949d0 // indirect
	github.com/lann/ps v0.0.0-20150810152359-62de8c46ede0 // indirect
	github.com/lib/pq v1.10.9 // indirect
	github.com/mattn/go-colorable v0.1.15 // indirect
	github.com/mattn/go-isatty v0.0.23 // indirect
	github.com/petermattis/goid v0.0.0-20261216001037-62aa10022a66 // indirect
	github.com/robfig/cron/v3 v3.0.1 // indirect
	github.com/rs/zerolog v1.35.1 // indirect
	github.com/u2takey/go-utils v0.3.1 // indirect
	github.com/vektah/gqlparser/v2 v2.5.36 // indirect
	go.mau.fi/libsignal v0.2.3 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/exp v0.0.0-20261214193729-c46b427933ef // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1 // indirect
)

replace go.mau.fi/whatsmeow => github.com/devlikeapro/whatsmeow v0.0.0-20261223033507-4bdb7a28616e // branch: fork-main-2026-12-22
