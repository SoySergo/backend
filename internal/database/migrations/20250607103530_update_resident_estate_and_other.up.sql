


ALTER TABLE translate_house_type
    ADD COLUMN description TEXT;

ALTER TABLE resident_estate
    ADD COLUMN preview_media TEXT;
ALTER TABLE resident_estate
    ADD COLUMN parrent_platform TEXT;
ALTER TABLE resident_estate
    ADD COLUMN parrent_platform_id INT;


ALTER TABLE media_resident_estate DROP COLUMN IF EXISTS heigth;
ALTER TABLE media_resident_estate
    ADD COLUMN height SMALLINT NOT NULL;