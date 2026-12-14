-- Enrollments made for children cannot be represented without child_id.
DELETE FROM public.enrollments WHERE child_id IS NOT NULL;
DROP INDEX IF EXISTS public.idx_enrollments_child;
DROP INDEX IF EXISTS public.uq_enrollments_active_child;
DROP INDEX IF EXISTS public.uq_enrollments_active;
ALTER TABLE public.enrollments DROP CONSTRAINT IF EXISTS enrollments_child_fkey;
ALTER TABLE public.enrollments DROP COLUMN IF EXISTS child_id;
CREATE UNIQUE INDEX uq_enrollments_active
  ON public.enrollments (course_id, user_id) WHERE status = 'active';
DROP TABLE IF EXISTS public.child_skill_levels;
DROP TABLE IF EXISTS public.children;
