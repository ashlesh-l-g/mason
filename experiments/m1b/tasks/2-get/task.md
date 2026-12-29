Write the handler `getProduct`. It answers GET requests to `/products/{id}` and returns one product.

Follow these steps in order. Whenever a step reports an error, send that error and stop.

1. Read the ID from the address. If it is not a whole number, or is less than 1, report status 400 with the message "invalid id".
2. Read the optional query parameter `view`. If it is present and not empty, it must be exactly `full` or `summary`. Otherwise report status 400 with the message "unknown view".
3. Find the product. If it does not exist, report status 404 with the message "product not found".
4. If the view is `summary`, send status 200 with an object that contains only two fields: `id` and `name`.
5. In every other case, send the whole product with status 200.
