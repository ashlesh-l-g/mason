Write the handler `deleteProduct`. It answers DELETE requests to `/products/{id}` and removes a product.

Follow these steps in order. Whenever a step reports an error, send that error and stop.

1. Read the ID from the address. If it is not a whole number, or is less than 1, report status 400 with the message "invalid id".
2. Find the product. If it does not exist, report status 404 with the message "product not found".
3. If the product's stock is more than zero, it may only be removed when the query parameter `force` is exactly `true`. Otherwise report status 409 with the message "product still in stock".
4. Remove the product.
5. Send status 204 with no body.
