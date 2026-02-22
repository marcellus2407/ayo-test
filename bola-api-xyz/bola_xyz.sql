-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Host: 127.0.0.1
-- Generation Time: Feb 22, 2026 at 09:54 PM
-- Server version: 10.4.32-MariaDB
-- PHP Version: 8.2.12

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Database: `bola_xyz`
--

-- --------------------------------------------------------

--
-- Table structure for table `cities`
--

CREATE TABLE `cities` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `name` varchar(150) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp(),
  `updated_at` timestamp NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  `deleted_at` timestamp NULL DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `cities`
--

INSERT INTO `cities` (`id`, `name`, `created_at`, `updated_at`, `deleted_at`) VALUES
(1, 'Jakarta', '2026-02-22 16:27:02', '2026-02-22 16:31:46', NULL);

-- --------------------------------------------------------

--
-- Table structure for table `matches`
--

CREATE TABLE `matches` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `kickoff_at` datetime NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp(),
  `updated_at` timestamp NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  `deleted_at` timestamp NULL DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `matches`
--

INSERT INTO `matches` (`id`, `kickoff_at`, `created_at`, `updated_at`, `deleted_at`) VALUES
(1, '2026-02-22 19:00:00', '2026-02-22 16:58:58', '2026-02-22 17:09:20', NULL),
(2, '2026-02-22 19:00:00', '2026-02-22 20:00:47', '2026-02-22 20:00:47', NULL),
(3, '2026-02-22 19:00:00', '2026-02-22 20:01:23', '2026-02-22 20:01:23', NULL),
(4, '2026-02-22 19:00:00', '2026-02-22 20:03:19', '2026-02-22 20:03:19', NULL);

-- --------------------------------------------------------

--
-- Table structure for table `match_goals`
--

CREATE TABLE `match_goals` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `participant_id` bigint(20) UNSIGNED NOT NULL,
  `player_id` bigint(20) UNSIGNED DEFAULT NULL,
  `external_player_name` varchar(150) DEFAULT NULL,
  `minute` smallint(5) UNSIGNED NOT NULL,
  `extra_minute` smallint(5) UNSIGNED DEFAULT 0,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp(),
  `deleted_at` timestamp NULL DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `match_goals`
--

INSERT INTO `match_goals` (`id`, `participant_id`, `player_id`, `external_player_name`, `minute`, `extra_minute`, `created_at`, `deleted_at`) VALUES
(1, 1, 4, NULL, 45, 2, '2026-02-22 17:47:48', NULL),
(2, 1, 4, NULL, 78, 0, '2026-02-22 17:47:57', NULL),
(3, 1, 4, NULL, 90, 0, '2026-02-22 17:48:07', NULL),
(4, 1, 3, NULL, 86, 0, '2026-02-22 17:48:18', NULL),
(5, 1, 3, NULL, 90, 3, '2026-02-22 17:49:30', NULL),
(6, 2, NULL, 'Pratama Arhan', 56, 0, '2026-02-22 17:52:56', NULL),
(7, 3, 3, NULL, 56, 0, '2026-02-22 20:02:43', NULL),
(8, 5, 3, NULL, 56, 0, '2026-02-22 20:02:51', NULL),
(9, 8, NULL, 'Arhan Pratama', 56, 0, '2026-02-22 20:04:36', NULL),
(10, 2, NULL, 'Arhan Pratama', 75, 0, '2026-02-22 20:04:52', NULL);

-- --------------------------------------------------------

--
-- Table structure for table `match_participants`
--

CREATE TABLE `match_participants` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `match_id` bigint(20) UNSIGNED NOT NULL,
  `team_id` bigint(20) UNSIGNED DEFAULT NULL,
  `external_team_name` varchar(150) DEFAULT NULL,
  `is_home` tinyint(1) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp(),
  `deleted_at` timestamp NULL DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `match_participants`
--

INSERT INTO `match_participants` (`id`, `match_id`, `team_id`, `external_team_name`, `is_home`, `created_at`, `deleted_at`) VALUES
(1, 1, 2, NULL, 1, '2026-02-22 16:58:58', NULL),
(2, 1, NULL, 'Persib Bandung', 0, '2026-02-22 16:58:58', NULL),
(3, 2, 2, NULL, 1, '2026-02-22 20:00:47', NULL),
(4, 2, NULL, 'Arema Malang', 0, '2026-02-22 20:00:47', NULL),
(5, 3, 2, NULL, 1, '2026-02-22 20:01:23', NULL),
(6, 3, NULL, 'Persibaya Surabaya', 0, '2026-02-22 20:01:23', NULL),
(7, 4, 3, NULL, 1, '2026-02-22 20:03:19', NULL),
(8, 4, NULL, 'Persib Bandung', 0, '2026-02-22 20:03:19', NULL);

-- --------------------------------------------------------

--
-- Table structure for table `players`
--

CREATE TABLE `players` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `team_id` bigint(20) UNSIGNED NOT NULL,
  `name` varchar(150) NOT NULL,
  `height_cm` smallint(5) UNSIGNED NOT NULL,
  `weight_kg` smallint(5) UNSIGNED NOT NULL,
  `position` enum('penyerang','gelandang','bertahan','penjaga gawang') NOT NULL,
  `jersey_number` tinyint(3) UNSIGNED NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp(),
  `updated_at` timestamp NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  `deleted_at` timestamp NULL DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

--
-- Dumping data for table `players`
--

INSERT INTO `players` (`id`, `team_id`, `name`, `height_cm`, `weight_kg`, `position`, `jersey_number`, `created_at`, `updated_at`, `deleted_at`) VALUES
(1, 1, 'Marko Simic', 187, 82, 'penyerang', 5, '2026-02-22 16:34:00', '2026-02-22 16:47:19', NULL),
(2, 1, 'Bambang Pamungkas', 175, 65, 'penyerang', 10, '2026-02-22 16:47:56', '2026-02-22 16:52:22', NULL),
(3, 2, 'Lionel Messi', 176, 60, 'penyerang', 10, '2026-02-22 17:38:04', '2026-02-22 17:38:04', NULL);

-- --------------------------------------------------------

--
-- Table structure for table `players_history`
--

CREATE TABLE `players_history` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `player_id` bigint(20) UNSIGNED NOT NULL,
  `team_id` bigint(20) UNSIGNED NOT NULL,
  `name` varchar(150) NOT NULL,
  `height_cm` smallint(5) UNSIGNED NOT NULL,
  `weight_kg` smallint(5) UNSIGNED NOT NULL,
  `position` enum('penyerang','gelandang','bertahan','penjaga gawang') NOT NULL,
  `jersey_number` tinyint(3) UNSIGNED NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

--
-- Dumping data for table `players_history`
--

INSERT INTO `players_history` (`id`, `player_id`, `team_id`, `name`, `height_cm`, `weight_kg`, `position`, `jersey_number`, `created_at`) VALUES
(1, 1, 1, 'Marko Simic', 187, 82, 'penyerang', 9, '2026-02-22 16:34:00'),
(3, 1, 1, 'Marko Simic', 187, 82, 'penyerang', 5, '2026-02-22 16:47:20'),
(4, 2, 1, 'Bambang Pamungkas', 175, 65, 'penyerang', 10, '2026-02-22 16:47:56'),
(6, 3, 2, 'Lionel Messi', 176, 60, 'penyerang', 10, '2026-02-22 17:38:04');

-- --------------------------------------------------------

--
-- Table structure for table `teams`
--

CREATE TABLE `teams` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `name` varchar(150) NOT NULL,
  `logo_url` varchar(255) DEFAULT NULL,
  `founded_year` year(4) NOT NULL,
  `headquarters_address` varchar(255) NOT NULL,
  `city_id` bigint(20) UNSIGNED NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp(),
  `updated_at` timestamp NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  `deleted_at` timestamp NULL DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `teams`
--

INSERT INTO `teams` (`id`, `name`, `logo_url`, `founded_year`, `headquarters_address`, `city_id`, `created_at`, `updated_at`, `deleted_at`) VALUES
(1, 'Persija Jakarta', 'https://example.com/logo_persija.png', '1928', 'Jl. XYZ, Cengkareng', 1, '2026-02-22 16:32:03', '2026-02-22 16:53:37', NULL),
(2, 'Team AYO Jakarta', 'https://example.com/logo.png', '2018', 'Jl. ZYX, Kebon Jeruk', 1, '2026-02-22 17:36:44', '2026-02-22 17:40:42', NULL);

-- --------------------------------------------------------

--
-- Table structure for table `teams_history`
--

CREATE TABLE `teams_history` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `team_id` bigint(20) UNSIGNED NOT NULL,
  `name` varchar(150) NOT NULL,
  `logo_url` varchar(255) DEFAULT NULL,
  `founded_year` year(4) NOT NULL,
  `headquarters_address` varchar(255) NOT NULL,
  `city_id` bigint(20) UNSIGNED NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `teams_history`
--

INSERT INTO `teams_history` (`id`, `team_id`, `name`, `logo_url`, `founded_year`, `headquarters_address`, `city_id`, `created_at`) VALUES
(1, 1, 'Persija Jakarta', 'https://example.com/logo.png', '1928', 'Jl. XYZ, Cengkareng', 1, '2026-02-22 16:32:03'),
(2, 1, 'Persija Jakarta', 'https://example.com/logo_persija.png', '1928', 'Jl. XYZ, Cengkareng', 1, '2026-02-22 16:32:49'),
(3, 2, 'Team AYO Jakarta', 'https://example.com/logo.png', '2018', 'Jl. ZYX, Kebon Jeruk', 1, '2026-02-22 17:36:44');

-- --------------------------------------------------------

--
-- Table structure for table `users`
--

CREATE TABLE `users` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `username` varchar(100) NOT NULL,
  `password` varchar(255) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp(),
  `updated_at` timestamp NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  `deleted_at` timestamp NULL DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `users`
--

INSERT INTO `users` (`id`, `username`, `password`, `created_at`, `updated_at`, `deleted_at`) VALUES
(1, 'admin', '$2a$10$OPTaySn.cfmbidQV8sixKeBXVwp1/Yx1Z/7pfiHvu/oFbmtixBxLq', '2026-02-20 15:26:41', '2026-02-20 15:26:41', NULL);

--
-- Indexes for dumped tables
--

--
-- Indexes for table `cities`
--
ALTER TABLE `cities`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_cities_deleted_at` (`deleted_at`);

--
-- Indexes for table `matches`
--
ALTER TABLE `matches`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_matches_kickoff` (`kickoff_at`),
  ADD KEY `idx_matches_deleted_at` (`deleted_at`);

--
-- Indexes for table `match_goals`
--
ALTER TABLE `match_goals`
  ADD PRIMARY KEY (`id`),
  ADD KEY `fk_mg_player` (`player_id`),
  ADD KEY `idx_mg_participant` (`participant_id`),
  ADD KEY `idx_mg_deleted_at` (`deleted_at`);

--
-- Indexes for table `match_participants`
--
ALTER TABLE `match_participants`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_mp_match` (`match_id`),
  ADD KEY `idx_mp_team` (`team_id`),
  ADD KEY `idx_mp_deleted_at` (`deleted_at`);

--
-- Indexes for table `players`
--
ALTER TABLE `players`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_team_jersey` (`team_id`,`jersey_number`,`deleted_at`),
  ADD KEY `idx_players_team_id` (`team_id`),
  ADD KEY `idx_players_deleted_at` (`deleted_at`);

--
-- Indexes for table `players_history`
--
ALTER TABLE `players_history`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_players_history_team_id` (`team_id`);

--
-- Indexes for table `teams`
--
ALTER TABLE `teams`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_teams_city_id` (`city_id`),
  ADD KEY `idx_teams_deleted_at` (`deleted_at`),
  ADD KEY `idx_teams_name` (`name`);

--
-- Indexes for table `teams_history`
--
ALTER TABLE `teams_history`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_teams_history_city_id` (`city_id`);

--
-- Indexes for table `users`
--
ALTER TABLE `users`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_users_username` (`username`),
  ADD KEY `idx_users_deleted_at` (`deleted_at`);

--
-- AUTO_INCREMENT for dumped tables
--

--
-- AUTO_INCREMENT for table `cities`
--
ALTER TABLE `cities`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=2;

--
-- AUTO_INCREMENT for table `matches`
--
ALTER TABLE `matches`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=5;

--
-- AUTO_INCREMENT for table `match_goals`
--
ALTER TABLE `match_goals`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=11;

--
-- AUTO_INCREMENT for table `match_participants`
--
ALTER TABLE `match_participants`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=9;

--
-- AUTO_INCREMENT for table `players`
--
ALTER TABLE `players`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=4;

--
-- AUTO_INCREMENT for table `players_history`
--
ALTER TABLE `players_history`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=7;

--
-- AUTO_INCREMENT for table `teams`
--
ALTER TABLE `teams`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=3;

--
-- AUTO_INCREMENT for table `teams_history`
--
ALTER TABLE `teams_history`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=4;

--
-- AUTO_INCREMENT for table `users`
--
ALTER TABLE `users`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=2;

--
-- Constraints for dumped tables
--

--
-- Constraints for table `match_goals`
--
ALTER TABLE `match_goals`
  ADD CONSTRAINT `fk_mg_participant` FOREIGN KEY (`participant_id`) REFERENCES `match_participants` (`id`) ON DELETE CASCADE,
  ADD CONSTRAINT `fk_mg_player_history` FOREIGN KEY (`player_id`) REFERENCES `players_history` (`id`);

--
-- Constraints for table `match_participants`
--
ALTER TABLE `match_participants`
  ADD CONSTRAINT `fk_mp_match` FOREIGN KEY (`match_id`) REFERENCES `matches` (`id`) ON DELETE CASCADE,
  ADD CONSTRAINT `fk_mp_team_history` FOREIGN KEY (`team_id`) REFERENCES `teams_history` (`id`);

--
-- Constraints for table `players`
--
ALTER TABLE `players`
  ADD CONSTRAINT `fk_players_team` FOREIGN KEY (`team_id`) REFERENCES `teams` (`id`) ON UPDATE CASCADE;

--
-- Constraints for table `teams`
--
ALTER TABLE `teams`
  ADD CONSTRAINT `fk_teams_city` FOREIGN KEY (`city_id`) REFERENCES `cities` (`id`) ON UPDATE CASCADE;
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
