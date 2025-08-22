const SCHEMAS = {
  RAW: "raw",
  STAGING: "staging", 
  MARTS: "marts"
};

const formatDate = (date) => {
  return date.toISOString().split('T')[0];
};

module.exports = { SCHEMAS, formatDate };
