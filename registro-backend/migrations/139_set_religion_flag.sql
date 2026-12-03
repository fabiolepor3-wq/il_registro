-- Religione: attiva il flag is_religion su tutte le materie REL / RELIGIONE esistenti
UPDATE subjects
SET is_religion = TRUE, is_judgment_only = TRUE
WHERE code = 'REL' OR name ILIKE '%RELIGIONE%';
