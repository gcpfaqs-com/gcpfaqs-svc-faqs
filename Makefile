start-db:
	bash bin/database/start.sh

stop-db:
	bash bin/database/stop.sh

start-rest:
	SERVER_ADDRESS=":8081" DATABASE_DSN="host=localhost port=5431 user=postgres password=postgres dbname=gcpfaqs-svc-faqs_test sslmode=disable" \
	bash bin/app/start-rest.sh

start-grpc:
	SERVER_ADDRESS=":8081" DATABASE_DSN="host=localhost port=5431 user=postgres password=postgres dbname=gcpfaqs-svc-faqs_test sslmode=disable" \
	bash bin/app/start-grpc.sh

tests:
	POSTGRES_TEST_DSN="host=localhost port=5431 user=postgres password=postgres dbname=gcpfaqs-svc-faqs_test sslmode=disable" \
	bash bin/app/tests.sh

proto:
	bash bin/app/proto.sh	