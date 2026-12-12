DELETE FROM instruments
WHERE exchange = 'NSE'
AND symbol IN ('RELIANCE', 'TCS', 'INFY', 'JIOFIN');
