### PATCH featureflag

```sh
  curl -X PATCH http://localhost:3000/featureflag/checkout -H "Authorization: service" -H "Content-Type: application/json" -d '{"flag_name": "new_name_invalid", "description": "new_description", "active": false}'
```

### GET featureflags

```sh
  curl http://localhost:3000/featureflag/checkout/all -H "Authorization: sdk" | jq
```

## Example

```sh
curl -i -X GET http://localhost:8080/health
```

### Create contenthub

```sh
curl -X PATCH http://localhost:3000/contenthub \
  -H "Authorization: service" \
  -H "Content-Type: application/json" \
  --data-binary @example/contenthub/create_balancer_strategy.json
```
