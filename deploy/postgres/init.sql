--
-- PostgreSQL database dump
--

\restrict 8Oyy9RVAgKesnMvKBjHPtgtP2QosqPvPux2dg6tdz7BJFXdg9WC1o1mT9v1BaKG

-- Dumped from database version 18.3
-- Dumped by pg_dump version 18.3

-- Started on 2026-04-27 17:48:53

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- TOC entry 222 (class 1259 OID 16514)
-- Name: hospitals; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.hospitals (
    id integer NOT NULL,
    name character varying(255) NOT NULL,
    code character varying(50) NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.hospitals OWNER TO postgres;

--
-- TOC entry 221 (class 1259 OID 16513)
-- Name: hospitals_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.hospitals_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.hospitals_id_seq OWNER TO postgres;

--
-- TOC entry 4962 (class 0 OID 0)
-- Dependencies: 221
-- Name: hospitals_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.hospitals_id_seq OWNED BY public.hospitals.id;


--
-- TOC entry 220 (class 1259 OID 16475)
-- Name: patients; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.patients (
    id integer NOT NULL,
    patient_hn character varying(50) NOT NULL,
    first_name_th character varying(100) DEFAULT ''::character varying NOT NULL,
    middle_name_th character varying(100) DEFAULT ''::character varying NOT NULL,
    last_name_th character varying(100) DEFAULT ''::character varying NOT NULL,
    first_name_en character varying(100) DEFAULT ''::character varying NOT NULL,
    middle_name_en character varying(100) DEFAULT ''::character varying NOT NULL,
    last_name_en character varying(100) DEFAULT ''::character varying NOT NULL,
    date_of_birth date,
    national_id character varying(20),
    passport_id character varying(20),
    phone_number character varying(20) DEFAULT ''::character varying NOT NULL,
    email character varying(255) DEFAULT ''::character varying NOT NULL,
    gender character(1),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    hospital_id integer,
    CONSTRAINT patients_gender_check CHECK ((gender = ANY (ARRAY['M'::bpchar, 'F'::bpchar]))),
    CONSTRAINT patients_identity_present CHECK (((national_id IS NOT NULL) OR (passport_id IS NOT NULL)))
);


ALTER TABLE public.patients OWNER TO postgres;

--
-- TOC entry 219 (class 1259 OID 16474)
-- Name: patients_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.patients_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.patients_id_seq OWNER TO postgres;

--
-- TOC entry 4963 (class 0 OID 0)
-- Dependencies: 219
-- Name: patients_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.patients_id_seq OWNED BY public.patients.id;


--
-- TOC entry 224 (class 1259 OID 16536)
-- Name: staff; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.staff (
    id integer NOT NULL,
    username character varying(100) NOT NULL,
    password_hash character varying(255) NOT NULL,
    hospital_id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.staff OWNER TO postgres;

--
-- TOC entry 223 (class 1259 OID 16535)
-- Name: staff_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.staff_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.staff_id_seq OWNER TO postgres;

--
-- TOC entry 4964 (class 0 OID 0)
-- Dependencies: 223
-- Name: staff_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.staff_id_seq OWNED BY public.staff.id;


--
-- TOC entry 4776 (class 2604 OID 16517)
-- Name: hospitals id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.hospitals ALTER COLUMN id SET DEFAULT nextval('public.hospitals_id_seq'::regclass);


--
-- TOC entry 4765 (class 2604 OID 16478)
-- Name: patients id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.patients ALTER COLUMN id SET DEFAULT nextval('public.patients_id_seq'::regclass);


--
-- TOC entry 4779 (class 2604 OID 16539)
-- Name: staff id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.staff ALTER COLUMN id SET DEFAULT nextval('public.staff_id_seq'::regclass);


--
-- TOC entry 4794 (class 2606 OID 16528)
-- Name: hospitals hospitals_code_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.hospitals
    ADD CONSTRAINT hospitals_code_key UNIQUE (code);


--
-- TOC entry 4796 (class 2606 OID 16526)
-- Name: hospitals hospitals_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.hospitals
    ADD CONSTRAINT hospitals_pkey PRIMARY KEY (id);


--
-- TOC entry 4788 (class 2606 OID 16508)
-- Name: patients patients_patient_hn_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.patients
    ADD CONSTRAINT patients_patient_hn_key UNIQUE (patient_hn);


--
-- TOC entry 4790 (class 2606 OID 16506)
-- Name: patients patients_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.patients
    ADD CONSTRAINT patients_pkey PRIMARY KEY (id);


--
-- TOC entry 4799 (class 2606 OID 16549)
-- Name: staff staff_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.staff
    ADD CONSTRAINT staff_pkey PRIMARY KEY (id);


--
-- TOC entry 4801 (class 2606 OID 16551)
-- Name: staff staff_username_hospital_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.staff
    ADD CONSTRAINT staff_username_hospital_id_key UNIQUE (username, hospital_id);


--
-- TOC entry 4784 (class 1259 OID 16534)
-- Name: idx_patients_hospital_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_patients_hospital_id ON public.patients USING btree (hospital_id);


--
-- TOC entry 4785 (class 1259 OID 16512)
-- Name: idx_patients_name_en; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_patients_name_en ON public.patients USING btree (first_name_en, last_name_en);


--
-- TOC entry 4786 (class 1259 OID 16511)
-- Name: idx_patients_name_th; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_patients_name_th ON public.patients USING btree (first_name_th, last_name_th);


--
-- TOC entry 4797 (class 1259 OID 16557)
-- Name: idx_staff_hospital_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_staff_hospital_id ON public.staff USING btree (hospital_id);


--
-- TOC entry 4791 (class 1259 OID 16509)
-- Name: uq_patients_national_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_patients_national_id ON public.patients USING btree (national_id) WHERE (national_id IS NOT NULL);


--
-- TOC entry 4792 (class 1259 OID 16510)
-- Name: uq_patients_passport_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX uq_patients_passport_id ON public.patients USING btree (passport_id) WHERE (passport_id IS NOT NULL);


--
-- TOC entry 4802 (class 2606 OID 16529)
-- Name: patients patients_hospital_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.patients
    ADD CONSTRAINT patients_hospital_id_fkey FOREIGN KEY (hospital_id) REFERENCES public.hospitals(id) ON DELETE RESTRICT;


--
-- TOC entry 4803 (class 2606 OID 16552)
-- Name: staff staff_hospital_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.staff
    ADD CONSTRAINT staff_hospital_id_fkey FOREIGN KEY (hospital_id) REFERENCES public.hospitals(id) ON DELETE RESTRICT;




-- Completed on 2026-04-27 17:48:54

--
-- PostgreSQL database dump complete
--

\unrestrict 8Oyy9RVAgKesnMvKBjHPtgtP2QosqPvPux2dg6tdz7BJFXdg9WC1o1mT9v1BaKG

