

CREATE UNIQUE INDEX uniq_estate_lang
ON resident_estate_description_translate (resident_estate_id, language);
