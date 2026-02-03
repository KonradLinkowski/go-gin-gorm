# go-gin-gorm

Simple crud implementation in **go**, **gin** and **gorm**

## Database

The project is using **sqlite** database currently

## Routes

All API endpoints can be accessed under `/v1` path

### Cats

- `GET` `/cats` - lists all cats
- `POST` `/cats` - creats a new cat
- `GET` `/cats/:id` - gets cat with speficied id
- `PUT` `/cats/:id` - updates cat with specified id
- `DELETE` `/cats/:id` - deletes cat with specified id

## Development

1. Run `make dev`
2. You can access API at `http://localhost:8080/v1`

## Building

1. Run `make build`
2. An executable file `./dist/build.exe` should appear

## Testing

1. Run `make test`
2. You should see results in the terminal
