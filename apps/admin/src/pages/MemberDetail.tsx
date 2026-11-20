import _ from "lodash";
import SaveIcon from "@mui/icons-material/SaveRounded";
import { useParams } from "react-router-dom";
import { useSuspenseQuery } from "@tanstack/react-query";
import Controller from "@/components/Controller";
import Form from "@/components/Form";
import ImageGallery from "@/components/ImageGallery";
import { form } from "@/config";
import Layout from "@/layouts/Layout";
import { type Member, memberQueries, useDeleteMemberImage, useReorderMemberImages, useUpdateMember, useUploadMemberImage } from "@/queries/member";

const MemberForm = () => {
  const id = _.toNumber(useParams().id);
  const { data: member } = useSuspenseQuery(memberQueries.detail(id));
  const updateMember = useUpdateMember(id);
  const uploadMemberImage = useUploadMemberImage(id);
  const deleteMemberImage = useDeleteMemberImage(id);
  const reorderMemberImages = useReorderMemberImages(id);

  // 失敗は通知に出るので、ここでは待つだけ
  const onUpload = (file: File) => uploadMemberImage.mutateAsync(file).then(_.noop, _.noop);

  return (
    <>
      <Controller items={[{ id: "member", text: "保存", icon: <SaveIcon /> }]} />
      <ImageGallery
        images={member.images}
        onUpload={onUpload}
        onDelete={(imageId) => deleteMemberImage.mutate(imageId)}
        onReorder={(ids) => reorderMemberImages.mutate(ids)}
      />
      {/* 立ち絵はフォームの外で変えるので渡さない(渡すと、変えたときに入力途中の内容が戻ってしまう) */}
      <Form id="member" items={form.member()} data={_.omit(member, "images")} onSubmit={(data: Member) => updateMember.mutate(data)} />
    </>
  );
};

export const MemberDetailPage = () => (
  <Layout title="メンバーの編集">
    <MemberForm />
  </Layout>
);

export default MemberDetailPage;
