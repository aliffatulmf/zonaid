# REST Endpoints

| Endpoint                | Parameters   | Description                                 |
|------------------------|--------------|---------------------------------------------|
| `/provinsi`            |              | Get all provinces                           |
| `/kota/{code}`         | `code` (int) | Get all cities/regencies in a province      |
| `/kecamatan/{code}`    | `code` (int) | Get all districts in a city/regency         |
| `/desa/{code}`         | `code` (int) | Get all villages/subdistricts in a district |

## Example Requests

### Get all provinces
```
GET /provinsi
```
Response:
```json
{
  "statusCode": 200,
  "data": [
    { "code": 32, "name": "Jawa Barat" },
    { "code": 33, "name": "Jawa Tengah" }
  ]
}
```

### Get all cities/regencies in a province
```
GET /kota/32
```
Response:
```json
{
  "statusCode": 200,
  "data": [
    { "code": 3273, "name": "Bandung" },
    { "code": 3271, "name": "Bekasi" }
  ]
}
```

### Get all districts in a city/regency
```
GET /kecamatan/3273
```
Response:
```json
{
  "statusCode": 200,
  "data": [
    { "code": 327301, "name": "Cicendo" },
    { "code": 327302, "name": "Andir" }
  ]
}
```

### Get all villages/subdistricts in a district
```
GET /desa/327301
```
Response:
```json
{
  "statusCode": 200,
  "data": [
    { "code": 32730101, "name": "Pasirkaliki", "kodepos": 40171 },
    { "code": 32730102, "name": "Cicendo", "kodepos": 40172 }
  ]
}
```

## Notes

- All responses are in JSON format: `{ "statusCode": 200, "data": [...] }`
- Use URL encoding for names containing spaces or special characters.
- For best performance, batch queries are not supported—fetch data per endpoint.
