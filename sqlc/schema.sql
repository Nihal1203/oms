CREATE TABLE users (
  id   BIGSERIAL PRIMARY KEY,
  firstName VARCHAR(250),
  lastName VARCHAR(250),
  email VARCHAR(250),
  password VARCHAR(250));



CREATE TABLE orders(
  id   BIGSERIAL PRIMARY KEY,
  userid BIGINT NOT NULL,
  orderdetails JSONB,
  status VARCHAR(50) NOT NULL,
  amount BIGINT NOT NULL,

  CONSTRAINT fk_order_user
  FOREIGN KEY (userid)
  REFERENCES users(id));


CREATE TABLE address (
    id BIGSERIAL PRIMARY KEY,
    line1 VARCHAR(250) NOT NULL,
    line2 VARCHAR(250),
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100) NOT NULL,
    zipcode VARCHAR(20) NOT NULL,
    userid BIGINT NOT NULL,

    CONSTRAINT fk_address_user
    FOREIGN KEY (userid)
    REFERENCES users(id)
);  



CREATE TABLE items(
id BIGSERIAL PRIMARY KEY,  
name VARCHAR(240) NOT NULL, 
price BIGINT NOT NULL
); 

CREATE TABLE email_templates(
  id BIGSERIAL PRIMARY KEY,
  template_key VARCHAR(150) NOT NULL,
  version INT NOT NULL DEFAULT 1,
  subject TEXT NOT NULL,
  body_html TEXT NOT NULL,
  body_text TEXT,
  variables JSONB NOT NULL DEFAULT '[]'::jsonb,
  status VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  UNIQUE (template_key, version)
);
