// db.js
import dotenv from 'dotenv';
import pkg from 'pg';

dotenv.config();

const { Pool } = pkg;

const pool = new Pool({
  host: 'localhost',
  port: process.env.POSTGRES_PORT || 5433,
  user: process.env.POSTGRES_USER || 'meal_user',
  password: process.env.POSTGRES_PASSWORD || 'meal_password',
  database: process.env.POSTGRES_DB || 'mealplanner',
});

export default pool;
