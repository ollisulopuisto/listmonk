import { z } from 'zod';

import { ColumnsContainerPropsSchema as BaseColumnsContainerPropsSchema } from '@usewaypoint/block-columns-container';

const BasePropsShape = BaseColumnsContainerPropsSchema.shape.props.unwrap().unwrap().shape as z.ZodRawShape;

const ColumnsTupleSchema = z.tuple([
  z.object({ childrenIds: z.array(z.string()) }),
  z.object({ childrenIds: z.array(z.string()) }),
  z.object({ childrenIds: z.array(z.string()) }),
]);

const ColumnsContainerPropsSchema = z.object({
  style: BaseColumnsContainerPropsSchema.shape.style,
  props: z
    .object({
      ...BasePropsShape,
      columns: ColumnsTupleSchema,
    })
    .optional()
    .nullable(),
});

// NOTE: @usewaypoint/block-columns-container ships zod 3 .d.ts types, which do not
// align with zod 4 generics, so z.infer of the base shape degrades. Declare the
// props type explicitly; the runtime schema above still validates every field.
export type ColumnsContainerProps = Omit<z.infer<typeof ColumnsContainerPropsSchema>, 'props'> & {
  props?:
    | ({
        columnsCount?: 2 | 3 | null;
        fixedWidths?: [number | null, number | null, number | null] | null;
        columnsGap?: number | null;
        contentAlignment?: 'top' | 'middle' | 'bottom' | null;
        columns: z.infer<typeof ColumnsTupleSchema>;
      } & Record<string, unknown>)
    | null;
};
export default ColumnsContainerPropsSchema;
