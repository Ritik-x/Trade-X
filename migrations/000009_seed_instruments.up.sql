INSERT INTO instruments (symbol, company_name, exchange)
VALUES
    ('RELIANCE', 'Reliance Industries Limited', 'NSE'),
    ('TCS', 'Tata Consultancy Services', 'NSE'),
    ('INFY', 'Infosys Limited', 'NSE'),
    ('JIOFIN', 'Jio Financial Services Limited', 'NSE')
ON CONFLICT (exchange, symbol) DO NOTHING;
