-- O login é case-insensitive. O índice impede contas duplicadas que diferem
-- apenas por maiúsculas/minúsculas.
CREATE UNIQUE INDEX users_email_lower_unique ON users (lower(email));
