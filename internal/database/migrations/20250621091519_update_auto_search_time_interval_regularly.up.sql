
ALTER TABLE auto_search_estate_settings
DROP COLUMN time;


ALTER TABLE auto_search_estate_settings
ADD COLUMN interval TEXT,
ADD COLUMN regularly TEXT;
