


ALTER TABLE auto_search_estate_settings
ADD COLUMN filter_id INTEGER;

ALTER TABLE auto_search_resident_estate_list
ADD COLUMN user_id INTEGER;

ALTER TABLE auto_search_estate_settings
ADD CONSTRAINT fk_auto_search_estate_settings_filter_id
FOREIGN KEY (filter_id)
REFERENCES resident_estate_filters(id)
ON DELETE CASCADE;

ALTER TABLE auto_search_resident_estate_list
ADD CONSTRAINT fk_auto_search_resident_estate_list_user_id
FOREIGN KEY (user_id)
REFERENCES users(id)
ON DELETE CASCADE;

