Write the handler `listProducts`. It answers GET requests to `/products` and returns one page of products.

Follow these steps in order. Whenever a step reports an error, send that error and stop.

1. Read the optional query parameter `page`. If it is missing or empty, use 1. If it is not a whole number, or is less than 1, report status 400 with the message "invalid page".
2. Read the optional query parameter `size`. If it is missing or empty, use 10. If it is not a whole number, or is less than 1, report status 400 with the message "invalid size". If it is more than 100, use 100.
3. Read the optional query parameter `search`. If it is not empty, keep only products whose name contains this text anywhere, treating upper and lower case letters as equal.
4. Sort the products by price, lowest first. Products with the same price are sorted by name in alphabetical order.
5. Remember how many products there are at this point. This is the total.
6. Pick out the products that belong on the requested page. Page 1 holds the first `size` products, page 2 the next ones, and so on. A page after the last one is empty and is not an error.
7. Send status 200 with an object that has four fields: `items` (the products on this page), `page`, `size` and `total`. When the page is empty, `items` must be an empty list and not null.
