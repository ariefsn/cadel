PORT ?= 3100

generate.gql:
	go run github.com/99designs/gqlgen generate

migrate.install:
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest && go install -tags 'mongodb' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

migrate.create:
	migrate create -ext json -dir ./migrations/mongo -seq ${name}

generate.client:
	rm -rf clients/${name} && \
	docker run --rm \
		-v ${PWD}:/local openapitools/openapi-generator-cli generate \
		-i /local/clients/json/${name}.json \
		-g go \
		-o /local/clients/${name} \
	  -p generateInterfaces=true \
		--package-name ${name} \
		--git-user-id masjidmuslim \
		--git-repo-id masjidmuslim/openapi/${name}

generate.client.alt:
	rm -rf clients/${name} && \
	java -jar /usr/local/bin/openapi-generator-cli.jar generate \
		-i clients/json/$(name).json \
		-g go \
		-o clients/$(name) \
		-p generateInterfaces=true \
		--package-name $(name) \
		--git-user-id masjidmuslim \
		--git-repo-id masjidmuslim/openapi/$(name)

kill.port:
	@PID=$$(lsof -ti tcp:$(PORT)); \
	if [ -z "$$PID" ]; then \
		echo "No process found on port $(PORT)"; \
	else \
		echo "Killing process on port $(PORT): PID=$$PID"; \
		kill -9 $$PID; \
	fi