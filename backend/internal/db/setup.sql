-- Trigger function
--It ensures that every time a row is inserted or updated in file_contents,
-- the search_vector column is automatically populated using to_tsvector() — which is PostgreSQL’s full-text indexing function.
CREATE FUNCTION update_search_vector() RETURNS trigger AS $$
BEGIN
  NEW.search_vector := to_tsvector('english', NEW.extracted_text);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger itself
CREATE TRIGGER file_contents_search_vector_trigger
BEFORE INSERT OR UPDATE ON file_contents
FOR EACH ROW EXECUTE FUNCTION update_search_vector();
