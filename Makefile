RESTO_IMAGE ?= bharathreddy97/resto
RESTO_TAG   ?= $(shell git describe --exact-match --tags)


create-image:
	docker build -f cmd/Dockerfile -t $(RESTO_IMAGE):$(RESTO_TAG) .
	docker push $(RESTO_IMAGE):$(RESTO_TAG)

run:
	kubectl set image deployment/resto resto=$(RESTO_IMAGE):$(RESTO_TAG)
	kubectl apply -f k8s/

clean-and-ingest-data:
	kubectl exec -i mysql-0 -- sh -c 'mysql -uroot -p"$$MYSQL_ROOT_PASSWORD"' < scripts/create_restaurants.sql

	




