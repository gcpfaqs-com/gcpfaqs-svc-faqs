start-db:
	bash bin/database/start.sh

stop-db:
	bash bin/database/stop.sh

start:
	SERVER_ADDRESS=":8081" DATABASE_DSN="host=localhost port=5431 user=postgres password=postgres dbname=gcpfaqs-svc-faqs_test sslmode=disable" \
	bash bin/app/start.sh

tests:
	POSTGRES_TEST_DSN="host=localhost port=5431 user=postgres password=postgres dbname=gcpfaqs-svc-faqs_test sslmode=disable" \
	bash bin/app/tests.sh