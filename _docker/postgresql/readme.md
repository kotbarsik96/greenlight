# Зайти в контейнер (psql)
docker exec -it lgf_postgres psql -U greenlight -W greenlight

# Миграция

## Создание:
```
migrate create -seq -ext .sql -dir ./_docker/postgresql/migrations create\_<название>\_table
```

## Запуск миграции:
```
migrate -path ./_docker/postgresql/migrations/ -database postgres://greenlight:pass@localhost/greenlight?sslmode=disable up 
```

при этом нужно либо авторизоватья под owner'ом, либо сделать:
```
ALTER DATABASE greenlight OWNER TO greenlight;
```

и если не поможет:
```
GRANT CREATE ON DATABASE greenlight TO greenlight;
```

