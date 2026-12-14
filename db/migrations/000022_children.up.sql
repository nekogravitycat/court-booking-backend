-- Children registered under a user account, and course enrollments made for them.

-- =========================================================
-- Table: children
-- Purpose: A guardian's child. Children have no account of their own; the
--          guardian enrolls, pays and is contacted on their behalf.
-- =========================================================
CREATE TABLE public.children (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    UUID NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
  name       TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 50),
  birth_date DATE NOT NULL,
  gender     TEXT NOT NULL CHECK (gender IN ('male', 'female', 'other')),
  is_active  BOOLEAN NOT NULL DEFAULT true,          -- Soft-delete flag
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  -- Target of the enrollments foreign key, so a child cannot be enrolled by another account.
  CONSTRAINT children_id_user_unique UNIQUE (id, user_id)
);

CREATE INDEX idx_children_user ON public.children (user_id) WHERE is_active;

-- Declared level per sport, mirroring user_skill_levels.
CREATE TABLE public.child_skill_levels (
  child_id    UUID NOT NULL REFERENCES public.children(id) ON DELETE CASCADE,
  sport_id    UUID NOT NULL,
  skill_level INTEGER NOT NULL CHECK (skill_level BETWEEN 1 AND 100),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (child_id, sport_id),
  FOREIGN KEY (sport_id, skill_level) REFERENCES public.skill_levels(sport_id, level)
);

-- child_id is NULL when the account holder attends in person.
ALTER TABLE public.enrollments ADD COLUMN child_id UUID;
ALTER TABLE public.enrollments ADD CONSTRAINT enrollments_child_fkey
  FOREIGN KEY (child_id, user_id) REFERENCES public.children(id, user_id);

-- One active seat per course for the account holder and for each child.
DROP INDEX public.uq_enrollments_active;
CREATE UNIQUE INDEX uq_enrollments_active
  ON public.enrollments (course_id, user_id) WHERE status = 'active' AND child_id IS NULL;
CREATE UNIQUE INDEX uq_enrollments_active_child
  ON public.enrollments (course_id, child_id) WHERE status = 'active' AND child_id IS NOT NULL;
CREATE INDEX idx_enrollments_child ON public.enrollments (child_id) WHERE child_id IS NOT NULL;
