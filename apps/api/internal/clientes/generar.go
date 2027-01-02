package clientes

//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0 -generate types,client -package productosapi -include-operation-ids listar-productos -o productosapi/cliente.gen.go ../../../../contracts/externos/grupo-3-productos.yaml
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0 -generate types,client -package ventasapi -include-operation-ids listar-ventas,consultar-venta -o ventasapi/cliente.gen.go ../../../../contracts/externos/grupo-9-ventas.yaml
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0 -generate types,client -package authapi -include-operation-ids iniciar-sesion,obtener-jwks -o authapi/cliente.gen.go ../../../../contracts/externos/grupo-6-auth.yaml
