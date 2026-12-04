### TODO

- TERMINAR DE IMPLEMENTAR REPOSITORIO

- ¿Aplicar una interfaz genérica con los métodos genéricos para cada Repositorio? (Podría ser overengineering)

- Middleware para errores globales

- En el servicio, context.Context (recomendado en producción):
Es convención pasar ctx context.Context como primer parámetro (GetById(ctx context.Context, id uint64)) para propagar cancelaciones si el cliente cierra la conexión HTTP antes de que termine la consulta a la base de datos. Para arrancar y probar el flujo, tu firma sin ctx funciona igual.